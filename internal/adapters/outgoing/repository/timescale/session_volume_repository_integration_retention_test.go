package timescale

import (
	"context"
	"testing"
)

func TestSessionVolumeRepository_Integration_DeletesRowsOlderThanThirtyDays(t *testing.T) {
	ctx := context.Background()
	repo, pool := openIntegrationSessionRepo(t, "ITEST_SV3", "ITEST_SV4")
	day := integrationSessionDay()
	old := day.AddDate(0, 0, -40)

	if err := repo.SaveSessionVolumes(ctx, old, map[string]int64{"ITEST_SV3": 1}, nil); err != nil {
		t.Fatalf("saving old row: %v", err)
	}
	if err := repo.SaveSessionVolumes(ctx, day, map[string]int64{"ITEST_SV3": 2}, nil); err != nil {
		t.Fatalf("saving today: %v", err)
	}

	var oldRows int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM session_volumes WHERE day = $1::date`, old).Scan(&oldRows); err != nil {
		t.Fatalf("counting old rows: %v", err)
	}
	if oldRows != 0 {
		t.Fatalf("old rows = %d, want the save to delete anything older than 30 days", oldRows)
	}
}
