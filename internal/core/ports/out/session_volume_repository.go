package out

import (
	"context"
	"time"
)

type SessionVolumeRepository interface {
	SaveSessionVolumes(ctx context.Context, day time.Time, pre, post map[string]int64) error
	GetSessionVolumes(ctx context.Context, symbols []string, day time.Time) (map[string]int64, map[string]int64, error)
	GetPostMarketVolumesForDay(ctx context.Context, symbols []string, day time.Time) (map[string]int64, error)
}
