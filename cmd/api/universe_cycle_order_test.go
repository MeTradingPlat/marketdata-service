package main

import (
	"context"
	"reflect"
	"testing"

	"github.com/MeTradingPlat/marketdata-service/internal/core/ports/out"
)

func TestRunSweepOrder_LiveFirst(t *testing.T) {
	var got []string
	step := func(n string) func() { return func() { got = append(got, n) } }
	runSweepOrder(sweepOrderSteps{
		liveRollout: func() bool { got = append(got, "live"); return true },
		d1:          step("d1"),
		beta:        step("beta"),
		h1:          step("h1"),
		m1:          func() int { got = append(got, "m1"); return 5 },
		prices:      func(n int) { got = append(got, "prices") },
	})
	want := []string{"live", "d1", "beta", "h1", "m1", "prices"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
}

func TestRunSweepOrder_RolloutAbortStopsCycle(t *testing.T) {
	called := false
	step := func() { called = true }
	runSweepOrder(sweepOrderSteps{liveRollout: func() bool { return false }, d1: step})
	if called {
		t.Fatal("d1 ran after aborted rollout")
	}
}

func TestShouldRefreshVolumeProfile(t *testing.T) {
	cases := []struct {
		skip  bool
		saved int
		want  bool
	}{{false, 10, true}, {true, 10, false}, {false, 0, false}}
	for _, c := range cases {
		if got := shouldRefreshVolumeProfile(c.skip, c.saved); got != c.want {
			t.Fatalf("skip=%v saved=%d got %v, want %v", c.skip, c.saved, got, c.want)
		}
	}
}

type fakeCompressionRepo struct {
	out.CandleRepository
	calls []bool
}

func (f *fakeCompressionRepo) SetCompressionScheduled(_ context.Context, on bool) error {
	f.calls = append(f.calls, on)
	return nil
}

func TestPauseCompressionScoped_ResumesOnEarlyReturn(t *testing.T) {
	repo := &fakeCompressionRepo{}
	func() {
		defer pauseCompressionScoped(context.Background(), repo)()
	}()
	if !reflect.DeepEqual(repo.calls, []bool{false, true}) {
		t.Fatalf("calls = %v, want [false true]", repo.calls)
	}
}
