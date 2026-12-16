package core

import (
	"testing"
	"time"
)

func TestShouldAutoRestore(t *testing.T) {
	signIn := time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC)
	now := Session(signIn.UnixNano())
	old := now - Session(time.Hour)
	point := Snapshot{Session: old, SavedAt: signIn.Add(-3 * time.Hour)}
	with := func(f func(*Settings)) Settings { s := DefaultSettings(); f(&s); return s }
	for _, c := range []struct {
		name         string
		set          Settings
		point        Snapshot
		now, handled Session
		want         bool
	}{
		{"new sign-in", DefaultSettings(), point, now, old, true},
		{"restarted halfway through last time", DefaultSettings(), point, now, 0, true},
		{"Afterboot reopened", DefaultSettings(), point, now, now, false},
		{"saved this sign-in", DefaultSettings(), Snapshot{Session: now}, now, old, false},
		{"unknown sign-in", DefaultSettings(), point, 0, old, false},
		{"paused", with(func(s *Settings) { s.Paused = true }), point, now, old, false},
		{"too old", with(func(s *Settings) { s.MaxAgeHours = 2 }), point, now, old, false},
		{"young enough", with(func(s *Settings) { s.MaxAgeHours = 4 }), point, now, old, true},
	} {
		if got, why := ShouldAutoRestore(c.set, c.point, c.now, c.handled); got != c.want {
			t.Errorf("%s: got %v (%s)", c.name, got, why)
		}
	}
}

func TestNormalized(t *testing.T) {
	got := Settings{SnapshotMinutes: 0, BootDelaySeconds: -5, CountdownSeconds: 9999, MaxAgeHours: -1}.Normalized()
	if got.SnapshotMinutes != 1 || got.BootDelaySeconds != 0 || got.CountdownSeconds != 300 || got.MaxAgeHours != 0 {
		t.Errorf("got %+v", got)
	}
}
