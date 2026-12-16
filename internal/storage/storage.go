// Package storage reads and writes Afterboot's files.
package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"afterboot/internal/core"
)

type Store struct{ Dir string }

// DefaultDir is %LOCALAPPDATA%\Afterboot.
func DefaultDir() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "Afterboot"), nil
}

// Afterboot keeps two snapshots. The current one is updated automatically. The
// restore point is what gets reopened: the previous sign-in's last snapshot, or
// one saved by hand. Automatic saves never touch it.
const (
	currentFile      = "current.json"
	restorePointFile = "restore-point.json"
	settingsFile     = "settings.json"
	stateFile        = "state.json"
)

func (s Store) SaveCurrent(snap core.Snapshot) error      { return s.save(currentFile, snap) }
func (s Store) SaveRestorePoint(snap core.Snapshot) error { return s.save(restorePointFile, snap) }
func (s Store) LoadCurrent() (core.Snapshot, error)       { return s.loadSnapshot(currentFile) }
func (s Store) LoadRestorePoint() (core.Snapshot, error)  { return s.loadSnapshot(restorePointFile) }

// PromoteOldSession turns the current snapshot into the restore point if it was
// taken before this sign-in.
func (s Store) PromoteOldSession(now core.Session) error {
	snap, err := s.loadSnapshot(currentFile)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	if now == 0 || snap.Session == now {
		return nil
	}
	return os.Rename(s.path(currentFile), s.path(restorePointFile))
}

// LoadSettings returns the defaults if there is no settings file yet or it can't be read.
func (s Store) LoadSettings() (core.Settings, error) {
	set := core.DefaultSettings()
	err := s.load(settingsFile, &set)
	if err != nil {
		set = core.DefaultSettings()
	}
	return set.Normalized(), err
}

func (s Store) SaveSettings(set core.Settings) error { return s.save(settingsFile, set) }

type state struct {
	Handled core.Session `json:"handledSession"`
}

// Handled is the last sign-in whose restore was finished, cancelled or skipped.
func (s Store) Handled() core.Session {
	var st state
	if s.load(stateFile, &st) != nil {
		return 0
	}
	return st.Handled
}

func (s Store) SetHandled(session core.Session) error { return s.save(stateFile, state{session}) }

func (s Store) path(name string) string { return filepath.Join(s.Dir, name) }

func (s Store) loadSnapshot(name string) (core.Snapshot, error) {
	var snap core.Snapshot
	if err := s.load(name, &snap); err != nil {
		return snap, err
	}
	if snap.Version != core.SnapshotVersion {
		return snap, fmt.Errorf("%s is from a different version of Afterboot", name)
	}
	return snap, nil
}

func (s Store) load(name string, v any) error {
	data, err := os.ReadFile(s.path(name))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("%s is damaged: %w", name, err)
	}
	return nil
}

func (s Store) save(name string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return s.writeSafely(s.path(name), data)
}

// writeSafely writes a temp file and swaps it in, so a power cut can't leave half a file.
func (s Store) writeSafely(path string, data []byte) error {
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(s.Dir, filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name()) // does nothing once renamed
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
