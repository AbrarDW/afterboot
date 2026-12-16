// Package storage reads and writes Afterboot's files.
package storage

import (
	"encoding/json"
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

func (s Store) snapshotPath() string { return filepath.Join(s.Dir, "current.json") }

func (s Store) SaveSnapshot(snap core.Snapshot) error {
	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return err
	}
	return s.writeSafely(s.snapshotPath(), data)
}

func (s Store) LoadSnapshot() (core.Snapshot, error) {
	var snap core.Snapshot
	data, err := os.ReadFile(s.snapshotPath())
	if err != nil {
		return snap, err
	}
	if err := json.Unmarshal(data, &snap); err != nil {
		return snap, fmt.Errorf("the snapshot file is damaged: %w", err)
	}
	if snap.Version != core.SnapshotVersion {
		return snap, fmt.Errorf("snapshot version %d is not supported", snap.Version)
	}
	return snap, nil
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
