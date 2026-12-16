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
	// TitleID stands in for the title, which is never stored: it can hold private
	// text, such as the first line of an unsaved note.
	TitleID  string `json:"titleId"`
	Class    string `json:"class"`
	Kind     Kind   `json:"kind"`
	Exe      string `json:"exe,omitempty"`
	Args     string `json:"args,omitempty"` // exactly as typed, without the program name
	AppID    string `json:"appId,omitempty"`
	Elevated bool   `json:"elevated,omitempty"`
	// Folders are the tabs of a File Explorer window, the visible one first.
	Folders []Folder `json:"folders,omitempty"`

	Placement *Placement `json:"placement,omitempty"`
	Handle    uintptr    `json:"-"` // only meaningful while the window is open
}

// Folder is one File Explorer location. Path is a shell path: an ordinary one
// such as C:\Users, or ::{...} for places like This PC.
type Folder struct {
	Path string `json:"path"`
	Name string `json:"name"`
}

const SnapshotVersion = 3

// Session identifies one Windows sign-in by the moment it happened, in
// nanoseconds since 1970. Zero means unknown.
type Session int64

type Snapshot struct {
	Version int       `json:"version"`
	SavedAt time.Time `json:"savedAt"`
	Session Session   `json:"session"`
	Windows []Window  `json:"windows"`
}

// storeAppName makes a readable name from an ID such as
// "Microsoft.WindowsCalculator_8wekyb3d8bbwe!App". Asking Windows for the Start
// menu name would be nicer, but it costs about 30 MB of memory.
func storeAppName(appID string) string {
	name, _, _ := strings.Cut(appID, "_")
	if strings.EqualFold(name, "windows.immersivecontrolpanel") {
		return "Settings"
	}
	name = name[strings.LastIndex(name, ".")+1:]
	if short := strings.TrimPrefix(name, "Windows"); short != "" {
		return short
	}
	return name
}

// ExeName returns the lower-case file name, e.g. "chrome.exe".
func ExeName(path string) string { return strings.ToLower(filepath.Base(path)) }

// Name is what we call the window's app in messages.
func (w Window) Name() string {
	if w.Kind == KindExplorer && len(w.Folders) > 0 {
		return w.Folders[0].Name
	}
	switch {
	case w.Kind == KindExplorer:
		return "File Explorer"
	case w.Kind == KindPackaged:
		return storeAppName(w.AppID)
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
