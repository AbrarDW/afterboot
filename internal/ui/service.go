// Package ui is the settings window. It runs in its own process, so the browser
// engine behind it only uses memory while the window is open.
package ui

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"afterboot/internal/core"
	"afterboot/internal/storage"
	"afterboot/internal/win"
)

// Service is what the Vue code can call. Its types are repeated in frontend/src/api.ts.
type Service struct {
	store   storage.Store
	view    string
	changed func() // tells the tray app to read the settings again
}

type SnapshotWindow struct {
	Name    string           `json:"name"`
	RuleKey string           `json:"ruleKey"`
	Detail  string           `json:"detail"`
	State   core.WindowState `json:"state"`
	Admin   bool             `json:"admin"`
}

type Snapshot struct {
	SavedAt string           `json:"savedAt"`
	Windows []SnapshotWindow `json:"windows"`
}

type State struct {
	Settings       core.Settings `json:"settings"`
	StartAtSignIn  bool          `json:"startAtSignIn"`
	AlwaysExcluded []string      `json:"alwaysExcluded"`
	RestorePoint   *Snapshot     `json:"restorePoint"`
	Current        *Snapshot     `json:"current"`
}

func (s *Service) StartView() string { return s.view }

func (s *Service) Load() State {
	set, err := s.store.LoadSettings()
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Printf("using default settings: %v", err)
	}
	return State{
		Settings:       set,
		StartAtSignIn:  win.AutoStartEnabled(),
		AlwaysExcluded: core.AlwaysExcluded(),
		RestorePoint:   describe(s.store.LoadRestorePoint()),
		Current:        describe(s.store.LoadCurrent()),
	}
}

// SaveSettings stores the settings and returns them as stored.
func (s *Service) SaveSettings(set core.Settings) (core.Settings, error) {
	// Pause belongs to the tray menu, which may have changed it meanwhile.
	stored, _ := s.store.LoadSettings()
	set.Paused = stored.Paused
	set = set.Normalized()
	if err := s.store.SaveSettings(set); err != nil {
		return stored, err
	}
	s.changed()
	return set, nil
}

func (s *Service) SetStartAtSignIn(on bool) (bool, error) {
	err := win.SetAutoStart(on)
	s.changed() // so the tray app logs it
	return win.AutoStartEnabled(), err
}

func describe(snap core.Snapshot, err error) *Snapshot {
	if err != nil {
		return nil
	}
	out := &Snapshot{SavedAt: snap.SavedAt.Format("2006-01-02T15:04:05Z07:00"), Windows: []SnapshotWindow{}}
	for _, w := range core.Expand(snap.Windows) {
		d := SnapshotWindow{Name: w.Name(), RuleKey: core.RuleKey(w), Detail: w.Exe, Admin: w.Elevated}
		switch {
		case w.Kind == core.KindPackaged:
			d.Detail = "Store app"
		case len(w.Folders) > 0:
			d.Detail = w.Folders[0].Path
		}
		if w.Placement != nil {
			d.State = w.Placement.State
		}
		out.Windows = append(out.Windows, d)
	}
	return out
}

// Views are the sections the window can open at.
var Views = []string{"settings", "apps", "snapshot"}

// Run shows the window and returns when it is closed. If one is already open for
// the same data folder, that one comes to the front instead.
func Run(store storage.Store, assets fs.FS, view, instance string, changed func()) error {
	if !slices.Contains(Views, view) {
		view = Views[0]
	}
	s := &Service{store: store, view: view, changed: changed}
	var ctx context.Context
	return wails.Run(&options.App{
		Title: "Afterboot", Width: 780, Height: 660, MinWidth: 600, MinHeight: 420,
		AssetServer: &assetserver.Options{Assets: assets},
		OnStartup:   func(c context.Context) { ctx = c },
		Bind:        []any{s},
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: instance,
			OnSecondInstanceLaunch: func(second options.SecondInstanceData) {
				if i := slices.Index(second.Args, "--view"); i >= 0 && i+1 < len(second.Args) {
					runtime.EventsEmit(ctx, "open-view", second.Args[i+1])
				}
				runtime.WindowUnminimise(ctx)
				runtime.Show(ctx)
			},
		},
		Windows: &windows.Options{
			Theme:               windows.SystemDefault,
			WebviewUserDataPath: filepath.Join(store.Dir, "webview"),
		},
	})
}
