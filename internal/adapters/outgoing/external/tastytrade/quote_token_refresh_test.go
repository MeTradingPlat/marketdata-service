package tastytrade

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rs/zerolog/log"
)

func newTestQuoteTokenServer(t *testing.T, handler func(w http.ResponseWriter, r *http.Request)) (*OAuth, *QuoteToken) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(handler))
	t.Cleanup(srv.Close)

	oauth := NewOAuth(OAuthConfig{
		BaseURL:      srv.URL,
		ClientID:     "cid",
		ClientSecret: "csecret",
		RefreshToken: "rtok",
	})
	oauth.accessToken = "access-1"
	qt := NewQuoteToken(oauth)
	return oauth, qt
}

func writeQuoteTokenJSON(w http.ResponseWriter, token, dxURL string) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"data": map[string]string{
			"token":      token,
			"dxlink-url": dxURL,
		},
	})
}

func TestDxLinkConn_UnauthorizedExpiredTokenRefreshesOnceForNConnections(t *testing.T) {
	const nConns = 5
	wsURL := startFakeDxLinkServer(t)

	var refreshCalls atomic.Int32
	var refreshStarted = make(chan struct{}, 1)
	var releaseRefresh = make(chan struct{})

	_, qt := newTestQuoteTokenServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api-quote-tokens" {
			http.NotFound(w, r)
			return
		}
		call := refreshCalls.Add(1)
		if call == 1 {
			select {
			case refreshStarted <- struct{}{}:
			default:
			}
			<-releaseRefresh
		}
		writeQuoteTokenJSON(w, "new-secret-quote-token", wsURL)
	})
	qt.mu.Lock()
	qt.token = "expired-quote-token"
	qt.dxlinkURL = wsURL
	qt.mu.Unlock()

	conns := make([]*DxLinkConn, nConns)
	for i := 0; i < nConns; i++ {
		c := NewDxLinkConn(qt.DxlinkURL, qt.Token)
		c.OnTokenRefresh(qt.RefreshIfToken)
		c.lastAuthToken.Store("expired-quote-token")
		c.closing.Store(true)
		c.handleUnauthorizedError(context.Background(), inboundEnvelope{
			Type:    "ERROR",
			Error:   "UNAUTHORIZED",
			Message: "Your authentication token has expired",
		})
		if !c.tokenExpired.Load() {
			t.Fatalf("conn %d expected tokenExpired=true", i)
		}
		c.closing.Store(false)
		conns[i] = c
		t.Cleanup(c.Close)
	}

	var wg sync.WaitGroup
	errs := make([]error, nConns)
	for i := 0; i < nConns; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			errs[idx] = conns[idx].performReconnect(context.Background())
		}(i)
	}

	select {
	case <-refreshStarted:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for quote token refresh to start")
	}
	time.Sleep(50 * time.Millisecond)
	close(releaseRefresh)
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			t.Fatalf("conn %d performReconnect failed: %v", i, err)
		}
		if !conns[i].Connected() {
			t.Fatalf("conn %d expected connected after refresh", i)
		}
		if conns[i].tokenExpired.Load() {
			t.Fatalf("conn %d expected tokenExpired=false after successful refresh", i)
		}
		if got, _ := conns[i].lastAuthToken.Load().(string); got != "new-secret-quote-token" {
			t.Fatalf("conn %d authenticated with unexpected token %q", i, got)
		}
	}
	if got := refreshCalls.Load(); got != 1 {
		t.Fatalf("expected exactly 1 quote token refresh, got %d", got)
	}
}

func TestDxLinkConn_PerformReconnectDoesNotConnectWhenTokenRefreshFails(t *testing.T) {
	var dialed atomic.Int32
	c := NewDxLinkConn(func() string {
		dialed.Add(1)
		return "ws://127.0.0.1:0"
	}, func() string { return "expired-tok" })
	t.Cleanup(c.Close)

	var refreshCalls atomic.Int32
	_, qt := newTestQuoteTokenServer(t, func(w http.ResponseWriter, r *http.Request) {
		refreshCalls.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	})
	c.OnTokenRefresh(qt.RefreshIfToken)
	c.lastAuthToken.Store("expired-tok")
	c.closing.Store(true)
	c.handleUnauthorizedError(context.Background(), inboundEnvelope{
		Type:    "ERROR",
		Error:   "UNAUTHORIZED",
		Message: "Your authentication token has expired",
	})
	c.closing.Store(false)

	err := c.performReconnect(context.Background())
	if err == nil {
		t.Fatal("expected performReconnect error when quote token refresh fails")
	}
	if refreshCalls.Load() != 1 {
		t.Fatalf("expected 1 refresh attempt, got %d", refreshCalls.Load())
	}
	if dialed.Load() != 0 {
		t.Fatalf("expected 0 Connect dial attempts when refresh fails, got %d", dialed.Load())
	}
	if !c.tokenExpired.Load() {
		t.Fatal("expected tokenExpired to remain true after failed refresh")
	}
}

func TestQuoteToken_RefreshUsesOwnContextAndLogsChangedWithoutToken(t *testing.T) {
	var buf bytes.Buffer
	prevLogger := log.Logger
	log.Logger = log.Output(&buf)
	t.Cleanup(func() { log.Logger = prevLogger })

	const secret1 = "SUPER_SECRET_TOKEN_ONE"
	const secret2 = "SUPER_SECRET_TOKEN_TWO"
	var call atomic.Int32

	_, qt := newTestQuoteTokenServer(t, func(w http.ResponseWriter, r *http.Request) {
		if call.Add(1) == 1 {
			time.Sleep(40 * time.Millisecond)
			writeQuoteTokenJSON(w, secret2, "wss://example.invalid")
			return
		}
		writeQuoteTokenJSON(w, secret2, "wss://example.invalid")
	})
	qt.mu.Lock()
	qt.token = secret1
	qt.mu.Unlock()

	canceledCtx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()

	err1 := qt.Refresh(canceledCtx)
	if err1 != context.Canceled {
		t.Fatalf("expected caller canceled error, got %v", err1)
	}
	deadline := time.Now().Add(2 * time.Second)
	for qt.Token() != secret2 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if qt.Token() != secret2 {
		t.Fatalf("expected shared refresh to complete despite canceled caller ctx")
	}

	if err := qt.Refresh(context.Background()); err != nil {
		t.Fatalf("second Refresh failed: %v", err)
	}

	out := buf.String()
	if strings.Contains(out, secret1) || strings.Contains(out, secret2) {
		t.Fatalf("log output leaked quote token: %s", out)
	}
	if !strings.Contains(out, `"changed":true`) || !strings.Contains(out, `"changed":false`) {
		t.Fatalf("expected both changed:true and changed:false in logs, got: %s", out)
	}
}
