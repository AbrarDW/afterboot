package ui

import (
	"encoding/json"
	"strings"
	"testing"

	"afterboot/internal/core"
	"afterboot/internal/storage"
)

func TestSaveKeepsPause(t *testing.T) {
	store := storage.Store{Dir: t.TempDir()}
	paused := core.DefaultSettings()
	paused.Paused = true
	store.SaveSettings(paused)

	told := 0
	s := &Service{store: store, send: func(string) bool { told++; return true }}
	edit := core.DefaultSettings() // the window doesn't know about Pause
	edit.SnapshotMinutes = 0
	edit.Apps = core.Rules{"a.exe": core.RuleNever, "b.exe": "nonsense"}
	got, err := s.SaveSettings(edit)
	if err != nil || !got.Paused || got.SnapshotMinutes != 1 || len(got.Apps) != 1 || told != 1 {
		t.Errorf("%+v, %v, told %d times", got, err, told)
	}
}

func TestSetPausedKeepsTheRest(t *testing.T) {
	store := storage.Store{Dir: t.TempDir()}
	set := core.DefaultSettings()
	set.Apps["a.exe"] = core.RuleNever
	store.SaveSettings(set)
	s := &Service{store: store, send: func(string) bool { return true }}
	if err := s.SetPaused(true); err != nil {
		t.Fatal(err)
	}
	if got, _ := store.LoadSettings(); !got.Paused || got.Apps["a.exe"] != core.RuleNever {
		t.Errorf("%+v", got)
	}
}

func TestCommandsNeedTheTrayApp(t *testing.T) {
	s := &Service{store: storage.Store{Dir: t.TempDir()}, send: func(string) bool { return false }}
	if s.SaveNow() == nil || s.RestoreNow() == nil {
		t.Error("expected an error when Afterboot isn't running")
	}
}

func TestDescribe(t *testing.T) {
	left, right := core.Rect{Left: -1920, Right: 0, Bottom: 1040}, core.Rect{Right: 2560, Bottom: 1400}
	normal := core.Rect{Left: 100, Top: 50, Right: 900, Bottom: 650}
	store := storage.Store{Dir: t.TempDir()}
	store.SaveCurrent(core.Snapshot{Version: core.SnapshotVersion, Windows: []core.Window{
		{Kind: core.KindDesktop, Exe: `C:\x\a.exe`, Placement: &core.Placement{State: core.StateNormal, Rect: normal, MonitorWork: right}},
		{Kind: core.KindDesktop, Exe: `C:\x\b.exe`, Elevated: true, Placement: &core.Placement{State: core.StateMaximized, Rect: normal, MonitorWork: left}},
		{Kind: core.KindDesktop, Exe: `C:\x\c.exe`, Placement: &core.Placement{State: core.StateMinimized, MonitorWork: right}},
		{Kind: core.KindDesktop, Exe: `C:\x\d.exe`},
	}})
	s := &Service{store: store}
	got := s.describe(store.LoadCurrent, core.Rules{"c.exe": core.RuleNever})
	if len(got.Screens) != 2 || got.Screens[0] != (Area{-1920, 0, 1920, 1040}) {
		t.Errorf("screens: %+v", got.Screens)
	}
	a, b, c, d := got.Windows[0], got.Windows[1], got.Windows[2], got.Windows[3]
	if a.Screen != 1 || *a.Rect != (Area{100, 50, 800, 600}) || a.Action != core.ActionLaunch {
		t.Errorf("normal window: %+v", a)
	}
	if b.Screen != 0 || *b.Rect != got.Screens[0] || b.Action != core.ActionAdmin {
		t.Errorf("maximized window: %+v", b)
	}
	if c.Rect != nil || c.Screen != 1 || c.Action != core.ActionNever {
		t.Errorf("minimized window: %+v", c)
	}
	if d.Rect != nil || d.Screen != -1 {
		t.Errorf("window without a position: %+v", d)
	}
}

func TestLoadWithoutFiles(t *testing.T) {
	s := &Service{store: storage.Store{Dir: t.TempDir()}}
	data, _ := json.Marshal(s.Load())
	// The Vue code relies on these being an object and null.
	for _, want := range []string{`"apps":{}`, `"restorePoint":null`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("missing %s in %s", want, data)
		}
	}
}
