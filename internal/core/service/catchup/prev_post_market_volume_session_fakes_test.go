package catchup

import (
	"context"
	"time"
)

type fakeSessionVolumeRepo struct {
	post map[string]int64
	err  error

	requestedDay time.Time
}

func (f *fakeSessionVolumeRepo) SaveSessionVolumes(context.Context, time.Time, map[string]int64, map[string]int64) error {
	return nil
}

func (f *fakeSessionVolumeRepo) GetSessionVolumes(context.Context, []string, time.Time) (map[string]int64, map[string]int64, error) {
	return nil, nil, f.err
}

func (f *fakeSessionVolumeRepo) GetPostMarketVolumesForDay(_ context.Context, _ []string, day time.Time) (map[string]int64, error) {
	f.requestedDay = day
	return f.post, f.err
}
