package storage

import (
	"errors"
	"os"
	"reflect"
	"testing"

	"afterboot/internal/core"
)

func snap(title string, session core.Session) core.Snapshot {
	return core.Snapshot{Version: core.SnapshotVersion, Session: session, Windows: []core.Window{{TitleID: title}}}
}

func pointTitle(t *testing.T, s Store) string {
	t.Helper()
	p, err := s.LoadRestorePoint()
	if err != nil || len(p.Windows) != 1 {
		t.Fatalf("restore point: %+v, %v", p, err)
	}
	return p.Windows[0].TitleID
}

func TestPromoteOldSession(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	if err := s.PromoteOldSession(1); err != nil {
		t.Fatalf("nothing saved yet: %v", err)
	}
	s.SaveRestorePoint(snap("older", 1))
	s.SaveCurrent(snap("draft", 2))
	s.SaveCurrent(snap("last", 2))

	// Same sign-in, or an unknown one: leave both files alone.
	for _, now := range []core.Session{2, 0} {
		if err := s.PromoteOldSession(now); err != nil || pointTitle(t, s) != "older" {
			t.Fatalf("session %d: err=%v point=%s", now, err, pointTitle(t, s))
		}
	}
	// New sign-in. A second call, as after a crash during restore, must not lose it.
	for range 2 {
		if err := s.PromoteOldSession(3); err != nil || pointTitle(t, s) != "last" {
			t.Fatalf("err=%v point=%s", err, pointTitle(t, s))
		}
	}
	files, _ := os.ReadDir(s.Dir)
	if len(files) != 1 {
		t.Errorf("unexpected files left: %v", files)
	}
}

func TestDamagedFiles(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	for _, name := range []string{currentFile, restorePointFile, settingsFile, stateFile} {
		os.WriteFile(s.path(name), []byte(`{"version":3,`), 0o600)
	}
	if s.PromoteOldSession(5) == nil {
		t.Error("damaged current snapshot accepted")
	}
	if _, err := s.LoadRestorePoint(); err == nil {
		t.Error("damaged restore point accepted")
	}
	if set, err := s.LoadSettings(); err == nil || !reflect.DeepEqual(set, core.DefaultSettings()) {
		t.Errorf("settings: %+v, %v", set, err)
	}
	if s.Handled() != 0 {
		t.Error("damaged state accepted")
	}
}

func TestSettingsAndState(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	if set, err := s.LoadSettings(); !errors.Is(err, os.ErrNotExist) || !reflect.DeepEqual(set, core.DefaultSettings()) {
		t.Fatalf("first run: %+v, %v", set, err)
	}
	// A partial file keeps the defaults for everything else.
	os.WriteFile(s.path(settingsFile), []byte(`{"showCountdown":false}`), 0o600)
	want := core.DefaultSettings()
	want.ShowCountdown = false
	if set, err := s.LoadSettings(); err != nil || !reflect.DeepEqual(set, want) {
		t.Fatalf("partial: %+v, %v", set, err)
	}
	s.SetHandled(42)
	if s.Handled() != 42 {
		t.Error("handled session not kept")
	}
}
