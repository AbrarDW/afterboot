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
	s := &Service{store: store, changed: func() { told++ }}
	edit := core.DefaultSettings() // the window doesn't know about Pause
	edit.SnapshotMinutes = 0
	edit.Apps = core.Rules{"a.exe": core.RuleNever, "b.exe": "nonsense"}
	got, err := s.SaveSettings(edit)
	if err != nil || !got.Paused || got.SnapshotMinutes != 1 || len(got.Apps) != 1 || told != 1 {
		t.Errorf("%+v, %v, told %d times", got, err, told)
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
