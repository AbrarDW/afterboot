package storage

import (
	"errors"
	"os"
	"testing"
	"time"

	"afterboot/internal/core"
)

func TestRoundTripAndReplace(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	if _, err := s.LoadSnapshot(); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing file: got %v", err)
	}
	for _, title := range []string{"first", "second"} {
		in := core.Snapshot{Version: core.SnapshotVersion, SavedAt: time.Now(), Windows: []core.Window{{Title: title}}}
		if err := s.SaveSnapshot(in); err != nil {
			t.Fatal(err)
		}
		out, err := s.LoadSnapshot()
		if err != nil || len(out.Windows) != 1 || out.Windows[0].Title != title {
			t.Fatalf("got %+v, %v", out, err)
		}
	}
	files, _ := os.ReadDir(s.Dir)
	if len(files) != 1 {
		t.Errorf("temp files left behind: %v", files)
	}
}

func TestDamagedFile(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	os.WriteFile(s.snapshotPath(), []byte(`{"version":1,`), 0o600)
	if _, err := s.LoadSnapshot(); err == nil {
		t.Fatal("expected an error")
	}
}
