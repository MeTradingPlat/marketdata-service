package configs

import "testing"

func TestLoad_LiveStartAndVolumeProfileDefaults(t *testing.T) {
	t.Setenv("LIVE_START_WINDOW_HOURS", "")
	t.Setenv("SKIP_VOLUME_PROFILE", "")
	c := Load()
	if c.LiveStartWindowHours != 24 || c.SkipVolumeProfile {
		t.Fatalf("defaults = (%d, %v), want (24, false)", c.LiveStartWindowHours, c.SkipVolumeProfile)
	}
	t.Setenv("LIVE_START_WINDOW_HOURS", "0")
	t.Setenv("SKIP_VOLUME_PROFILE", "true")
	c = Load()
	if c.LiveStartWindowHours != 24 || !c.SkipVolumeProfile {
		t.Fatalf("overrides = (%d, %v), want (24, true)", c.LiveStartWindowHours, c.SkipVolumeProfile)
	}
	t.Setenv("LIVE_START_WINDOW_HOURS", "6")
	if got := Load().LiveStartWindowHours; got != 6 {
		t.Fatalf("6 = %d, want 6", got)
	}
}
