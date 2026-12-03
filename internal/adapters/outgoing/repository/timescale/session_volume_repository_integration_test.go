package timescale

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func openIntegrationSessionRepo(t *testing.T, symA, symB string) (*SessionVolumeRepository, *pgxpool.Pool) {
	t.Helper()
	_, pool := openIntegrationRepo(t)
	for _, sym := range []string{symA, symB} {
		setupIntegrationSymbol(t, pool, sym)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM session_volumes WHERE symbol_id IN (SELECT symbol_id FROM tracked_symbols WHERE symbol IN ($1, $2))`, symA, symB)
	})
	return NewSessionVolumeRepository(pool), pool
}

func integrationSessionDay() time.Time {
	loc, _ := time.LoadLocation("America/New_York")
	return time.Date(2026, 12, 1, 0, 0, 0, 0, loc)
}

func TestSessionVolumeRepository_Integration_ReadsOnlyTheExactDay(t *testing.T) {
	ctx := context.Background()
	repo, _ := openIntegrationSessionRepo(t, "ITEST_SV1", "ITEST_SV2")
	day := integrationSessionDay()
	yesterday := day.AddDate(0, 0, -1)

	if err := repo.SaveSessionVolumes(ctx, yesterday, map[string]int64{"ITEST_SV1": 1, "ITEST_SV2": 2}, map[string]int64{"ITEST_SV1": 10}); err != nil {
		t.Fatalf("saving yesterday: %v", err)
	}
	if err := repo.SaveSessionVolumes(ctx, day, map[string]int64{"ITEST_SV1": 3, "ITEST_SV2": 4}, map[string]int64{"ITEST_SV2": 40}); err != nil {
		t.Fatalf("saving today: %v", err)
	}

	pre, post, err := repo.GetSessionVolumes(ctx, []string{"ITEST_SV1", "ITEST_SV2"}, day)
	if err != nil {
		t.Fatalf("reading today: %v", err)
	}
	if pre["ITEST_SV1"] != 3 || pre["ITEST_SV2"] != 4 || post["ITEST_SV2"] != 40 || len(post) != 1 {
		t.Fatalf("pre=%v post=%v, want today's rows only", pre, post)
	}

	volumes, err := repo.GetPostMarketVolumesForDay(ctx, []string{"ITEST_SV1", "ITEST_SV2"}, day)
	if err != nil {
		t.Fatalf("reading post market volumes: %v", err)
	}
	if len(volumes) != 1 || volumes["ITEST_SV2"] != 40 {
		t.Fatalf("post market volumes = %v, want only SV2 with 40", volumes)
	}
}
