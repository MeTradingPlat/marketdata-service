package main

import (
	"context"
	"testing"
	"time"
)

type fakeSessionVolumeRepo struct {
	pre    map[string]int64
	post   map[string]int64
	getErr error

	savedDay  time.Time
	savedPre  map[string]int64
	savedPost map[string]int64
}

func (f *fakeSessionVolumeRepo) SaveSessionVolumes(_ context.Context, day time.Time, pre, post map[string]int64) error {
	f.savedDay, f.savedPre, f.savedPost = day, pre, post
	return nil
}

func (f *fakeSessionVolumeRepo) GetSessionVolumes(context.Context, []string, time.Time) (map[string]int64, map[string]int64, error) {
	return f.pre, f.post, f.getErr
}

func (f *fakeSessionVolumeRepo) GetPostMarketVolumesForDay(context.Context, []string, time.Time) (map[string]int64, error) {
	return f.post, f.getErr
}

func TestSessionVolumes_PrefersTheExtendedSources(t *testing.T) {
	extended, extendedBaseline := int64(4_700_000), int64(490_000)
	dayVolume, preMarketEnd, regularEnd := int64(5_000_000), int64(480_000), int64(4_000_000)

	pre, hasPre, post, hasPost := sessionVolumes(&extended, &extendedBaseline, &dayVolume, &preMarketEnd, &regularEnd)
	if !hasPre || pre != 490_000 || !hasPost || post != 4_210_000 {
		t.Fatalf("pre=%d/%v post=%d/%v, want 490000 and 4210000", pre, hasPre, post, hasPost)
	}
}

func TestSessionVolumes_WithoutABaselineFallsBackToTheBoundaries(t *testing.T) {
	extended := int64(4_700_000)
	dayVolume, preMarketEnd, regularEnd := int64(5_000_000), int64(480_000), int64(4_000_000)

	pre, hasPre, post, hasPost := sessionVolumes(&extended, nil, &dayVolume, &preMarketEnd, &regularEnd)
	if !hasPre || pre != 480_000 || !hasPost || post != 1_000_000 {
		t.Fatalf("pre=%d/%v post=%d/%v, want 480000 and 1000000", pre, hasPre, post, hasPost)
	}
}

func TestSessionVolumes_WithoutRegularEndNorExtendedThereIsNoPost(t *testing.T) {
	dayVolume, preMarketEnd := int64(5_000_000), int64(480_000)

	if _, _, _, hasPost := sessionVolumes(nil, nil, &dayVolume, &preMarketEnd, nil); hasPost {
		t.Fatal("without a regular-end boundary nor extended volume there is no post market volume")
	}
}

func TestSessionVolumes_NegativePostMarketVolumeIsZero(t *testing.T) {
	extended, extendedBaseline := int64(400_000), int64(490_000)
	dayVolume, preMarketEnd, regularEnd := int64(5_000_000), int64(480_000), int64(4_000_000)

	if _, _, post, hasPost := sessionVolumes(&extended, &extendedBaseline, &dayVolume, &preMarketEnd, &regularEnd); !hasPost || post != 0 {
		t.Fatalf("post=%d/%v, want 0 when extended volume is below its baseline", post, hasPost)
	}
	aboveDayVolume := int64(3_900_000)
	if _, _, post, hasPost := sessionVolumes(nil, nil, &aboveDayVolume, &preMarketEnd, &regularEnd); !hasPost || post != 0 {
		t.Fatalf("post=%d/%v, want 0 when dayVolume is below the close boundary", post, hasPost)
	}
}

func TestSessionVolumes_WithoutPreMarketEndNorBaselineThereIsNoPre(t *testing.T) {
	extended, dayVolume, regularEnd := int64(4_700_000), int64(5_000_000), int64(4_000_000)

	if _, hasPre, _, _ := sessionVolumes(&extended, nil, &dayVolume, nil, &regularEnd); hasPre {
		t.Fatal("without a pre-market boundary nor a baseline there is no pre market volume")
	}
}
