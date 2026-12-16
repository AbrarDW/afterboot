package core

import (
	"strings"
	"time"
)

type Settings struct {
	SnapshotMinutes  int   `json:"snapshotMinutes"`
	BootDelaySeconds int   `json:"bootDelaySeconds"`
	ShowCountdown    bool  `json:"showCountdown"`
	CountdownSeconds int   `json:"countdownSeconds"`
	MaxAgeHours      int   `json:"maxAgeHours"` // 0 means no limit
	Paused           bool  `json:"paused"`
	Apps             Rules `json:"apps"`
}

func DefaultSettings() Settings {
	return Settings{SnapshotMinutes: 5, BootDelaySeconds: 20, ShowCountdown: true, CountdownSeconds: 10, Apps: Rules{}}
}

// Normalized pulls hand-edited values back into a sensible range.
func (s Settings) Normalized() Settings {
	s.SnapshotMinutes = min(max(s.SnapshotMinutes, 1), 24*60)
	s.BootDelaySeconds = min(max(s.BootDelaySeconds, 0), 3600)
	s.CountdownSeconds = min(max(s.CountdownSeconds, 1), 300)
	s.MaxAgeHours = min(max(s.MaxAgeHours, 0), 24*365)
	apps := Rules{}
	for app, rule := range s.Apps {
		if rule == RuleLaunch || rule == RuleReposition || rule == RuleNever {
			apps[strings.ToLower(app)] = rule
		}
	}
	s.Apps = apps
	return s
}

// ShouldAutoRestore decides whether this sign-in gets an automatic restore.
// If not, reason says why, for the log.
func ShouldAutoRestore(set Settings, point Snapshot, now, handled Session) (ok bool, reason string) {
	switch {
	case now == 0:
		return false, "couldn't tell when you signed in"
	case handled == now:
		return false, "already handled for this sign-in"
	case point.Session == now:
		return false, "the snapshot is from this sign-in"
	case set.Paused:
		return false, "Afterboot is paused"
	case set.MaxAgeHours > 0 && time.Unix(0, int64(now)).Sub(point.SavedAt) > time.Duration(set.MaxAgeHours)*time.Hour:
		return false, "the snapshot is too old"
	}
	return true, ""
}
