// Package core holds Afterboot's decisions. It makes no Windows calls.
package core

import (
	"path/filepath"
	"strings"
	"time"
)

type Kind string

const (
	KindDesktop  Kind = "desktop"
	KindConsole  Kind = "console"
	KindExplorer Kind = "explorer"
	KindPackaged Kind = "packaged" // Store and other packaged apps
)

// Window is one open top-level window.
type Window struct {
	Title    string `json:"title"`
	Class    string `json:"class"`
	Kind     Kind   `json:"kind"`
	Exe      string `json:"exe,omitempty"`
	Args     string `json:"args,omitempty"` // exactly as typed, without the program name
	AppID    string `json:"appId,omitempty"`
	Elevated bool   `json:"elevated,omitempty"`

	Placement *Placement `json:"placement,omitempty"`
	Handle    uintptr    `json:"-"` // only meaningful while the window is open
}

const SnapshotVersion = 2

// Session identifies one Windows sign-in by the moment it happened, in
// nanoseconds since 1970. Zero means unknown.
type Session int64

type Snapshot struct {
	Version int       `json:"version"`
	SavedAt time.Time `json:"savedAt"`
	Session Session   `json:"session"`
	Windows []Window  `json:"windows"`
}

// ExeName returns the lower-case file name, e.g. "chrome.exe".
func ExeName(path string) string { return strings.ToLower(filepath.Base(path)) }

// Name is what we call the window's app in messages.
func (w Window) Name() string {
	if w.Kind == KindExplorer || w.Kind == KindPackaged || w.Exe == "" {
		return w.Title
	}
	base := filepath.Base(w.Exe)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

// ArgsOf removes the program name from a full command line.
func ArgsOf(cmdline, exe string) string {
	s := strings.TrimSpace(cmdline)
	if strings.HasPrefix(s, `"`) {
		if end := strings.Index(s[1:], `"`); end >= 0 {
			return strings.TrimSpace(s[end+2:])
		}
		return ""
	}
	// An unquoted path may itself contain spaces.
	if len(s) >= len(exe) && exe != "" && strings.EqualFold(s[:len(exe)], exe) {
		return strings.TrimSpace(s[len(exe):])
	}
	if i := strings.IndexAny(s, " \t"); i >= 0 {
		return strings.TrimSpace(s[i:])
	}
	return ""
}
