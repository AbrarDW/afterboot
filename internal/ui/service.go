// Package ui is the settings window. It runs in its own process, so the browser
// engine behind it only uses memory while the window is open.
package ui

import (
	"cmp"
	"context"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"afterboot/internal/appinfo"
	"afterboot/internal/core"
	"afterboot/internal/instance"
	"afterboot/internal/storage"
	"afterboot/internal/win"
)

// Service is what the Vue code can call. Its types are repeated in frontend/src/api.ts.
type Service struct {
	store storage.Store
	view  string
	send  func(message string) bool // reaches the tray app, if it is running
	names sync.Map                  // program path to name, since reading it opens the file
}

type SnapshotWindow struct {
	Name    string           `json:"name"` // the folder, for File Explorer
	App     string           `json:"app"`
	RuleKey string           `json:"ruleKey"`
	Detail  string           `json:"detail"`
	Icon    string           `json:"icon"` // what to ask Icon for
	State   core.WindowState `json:"state"`
	Rect    *Area            `json:"rect"`   // nil if unknown or minimized
	Screen  int              `json:"screen"` // index into Screens, or -1
	// Action is what a restore would do with it, and Reason why, if that is unusual.
	Action         core.Action `json:"action"`
	Reason         string      `json:"reason"`
	RestoresItself bool        `json:"restoresItself"`
}

// Area is a position and size in physical pixels.
type Area struct {
	X int32 `json:"x"`
	Y int32 `json:"y"`
	W int32 `json:"w"`
	H int32 `json:"h"`
}

type Snapshot struct {
	SavedAt string           `json:"savedAt"`
	Screens []Area           `json:"screens"` // left to right
	Windows []SnapshotWindow `json:"windows"` // front to back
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
		RestorePoint:   s.describe(s.store.LoadRestorePoint, set.Apps),
		Current:        s.describe(s.store.LoadCurrent, set.Apps),
	}
}

// SaveSettings stores the settings and returns them as stored.
func (s *Service) SaveSettings(set core.Settings) (core.Settings, error) {
	// Pause can change in the tray menu meanwhile, so it has its own call.
	stored, _ := s.store.LoadSettings()
	set.Paused = stored.Paused
	set = set.Normalized()
	if err := s.store.SaveSettings(set); err != nil {
		return stored, err
	}
	s.send(instance.SettingsChanged)
	return set, nil
}

func (s *Service) SetStartAtSignIn(on bool) (bool, error) {
	err := win.SetAutoStart(on)
	s.send(instance.SettingsChanged) // so the tray app logs it
	return win.AutoStartEnabled(), err
}

func (s *Service) SetPaused(on bool) error {
	set, err := s.store.LoadSettings()
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	set.Paused = on
	if err := s.store.SaveSettings(set); err != nil {
		return err
	}
	s.send(instance.SettingsChanged)
	return nil
}

var errNotRunning = errors.New("Afterboot isn't running. Start it from the Start menu, then try again")

// SaveNow has the tray app save what is open, and returns once it has.
func (s *Service) SaveNow() error {
	before, _ := s.store.LoadRestorePoint()
	if !s.send(instance.SaveNow) {
		return errNotRunning
	}
	for start := time.Now(); time.Since(start) < 5*time.Second; time.Sleep(50 * time.Millisecond) {
		if now, err := s.store.LoadRestorePoint(); err == nil && !now.SavedAt.Equal(before.SavedAt) {
			return nil
		}
	}
	return errors.New("Afterboot may be busy restoring. Try again in a moment")
}

// RestoreNow starts a restore. The tray app reports the result.
func (s *Service) RestoreNow() error {
	if !s.send(instance.RestoreNow) {
		return errNotRunning
	}
	return nil
}

// Icon returns a data URL, or "" if there is no icon.
func (s *Service) Icon(path string) string {
	url, err := appinfo.Icon(path)
	if err != nil {
		return ""
	}
	return url
}

// appName prefers the program's own name, "Google Chrome", to its file name, "chrome".
func (s *Service) appName(w core.Window) string {
	switch w.Kind {
	case core.KindExplorer:
		return "File Explorer"
	case core.KindPackaged:
		return w.Name()
	}
	if name, ok := s.names.Load(w.Exe); ok {
		return name.(string)
	}
	name := appinfo.Name(w.Exe)
	if name == "" || len(name) > 40 { // some programs put a sentence there
		name = w.Name()
	}
	s.names.Store(w.Exe, name)
	return name
}

func (s *Service) describe(load func() (core.Snapshot, error), rules core.Rules) *Snapshot {
	snap, err := load()
	if err != nil {
		return nil
	}
	out := &Snapshot{SavedAt: snap.SavedAt.Format(time.RFC3339), Windows: []SnapshotWindow{}}
	var screens []core.Rect
	screens, out.Screens = screensOf(snap.Windows)
	for _, step := range core.Preview(snap.Windows, rules) {
		w := step.Window
		d := SnapshotWindow{
			Name: s.appName(w), App: s.appName(w), RuleKey: core.RuleKey(w), Detail: w.Exe, Icon: w.Exe, Screen: -1,
			Action: step.Action, Reason: step.Reason, RestoresItself: core.RestoresItself(w),
		}
		switch {
		case w.Kind == core.KindPackaged:
			d.Detail, d.Icon = "Store app", appinfo.StoreApp(w.AppID)
		case len(w.Folders) > 0:
			d.Name, d.Detail = w.Name(), w.Folders[0].Path
			if strings.HasPrefix(d.Detail, "::") { // a place like This PC has no readable path
				d.Detail = ""
			}
		}
		if p := w.Placement; p != nil {
			d.State = p.State
			d.Screen = slices.Index(screens, p.MonitorWork)
			switch p.State {
			case core.StateNormal:
				d.Rect = area(p.Rect)
			case core.StateMaximized:
				d.Rect = area(p.MonitorWork)
			}
		}
		out.Windows = append(out.Windows, d)
	}
	return out
}

func area(r core.Rect) *Area { return &Area{r.Left, r.Top, r.Right - r.Left, r.Bottom - r.Top} }

// screensOf lists the screens that had windows on them, left to right.
func screensOf(list []core.Window) ([]core.Rect, []Area) {
	var screens []core.Rect
	for _, w := range list {
		if w.Placement != nil && !slices.Contains(screens, w.Placement.MonitorWork) {
			screens = append(screens, w.Placement.MonitorWork)
		}
	}
	slices.SortFunc(screens, func(a, b core.Rect) int {
		return cmp.Or(cmp.Compare(a.Left, b.Left), cmp.Compare(a.Top, b.Top))
	})
	areas := []Area{}
	for _, r := range screens {
		areas = append(areas, *area(r))
	}
	return screens, areas
}

// Views are the sections the window can open at.
var Views = []string{"desktop", "rules", "settings"}

// Run shows the window and returns when it is closed. If one is already open for
// the same data folder, that one comes to the front instead.
func Run(store storage.Store, assets fs.FS, view, lock string, send func(string) bool) error {
	if !slices.Contains(Views, view) {
		view = Views[0]
	}
	s := &Service{store: store, view: view, send: send}
	var ctx context.Context
	return wails.Run(&options.App{
		Title: "Afterboot", Width: 960, Height: 640, MinWidth: 600, MinHeight: 420,
		Frameless:   true, // the page draws its own title bar
		AssetServer: &assetserver.Options{Assets: assets},
		OnStartup:   func(c context.Context) { ctx = c },
		Bind:        []any{s},
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: lock,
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
