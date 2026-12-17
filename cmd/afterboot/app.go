package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"

	"afterboot/internal/core"
	"afterboot/internal/dialog"
	"afterboot/internal/instance"
	"afterboot/internal/restore"
	"afterboot/internal/storage"
	"afterboot/internal/tray"
	"afterboot/internal/win"
)

type app struct {
	store   storage.Store
	session core.Session
	tray    *tray.Tray
	// dataFlag is the --data value to pass on to the settings window.
	dataFlag string
	wake     chan struct{} // the snapshot interval may have changed

	busy       sync.Mutex    // held during a restore or a save by hand
	waiting    atomic.Bool   // in the delay after sign-in
	restoreNow chan struct{} // ends that delay early

	saveMu   sync.Mutex  // held while the current snapshot is written
	settled  atomic.Bool // the sign-in restore is finished, cancelled or skipped
	shutdown atomic.Bool // Windows is closing apps, so what's open means nothing

	mu       sync.Mutex // guards the fields below
	settings core.Settings
	report   string
	admin    []core.Step // apps the report offers to open as administrator
}

func newApp(store storage.Store, session core.Session) *app {
	a := &app{store: store, session: session, restoreNow: make(chan struct{}, 1), wake: make(chan struct{}, 1)}
	a.tray = &tray.Tray{
		OnBalloonClick: func() { go a.showReport() },
		OnShutdown:     a.onShutdown,
		OnShutdownCancelled: func() {
			a.shutdown.Store(false)
			log.Print("shutdown cancelled; automatic snapshots continue")
		},
	}
	a.tray.Items = []tray.Item{
		{Label: "Restore now", Run: func() { go a.onRestore() }},
		{Label: "Save snapshot now", Run: func() { go a.onSave(true) }},
		{},
		{Label: "View last snapshot", Run: func() { a.openWindow("desktop") }},
		{Label: "Settings", Run: func() { a.openWindow("settings") }},
		{},
		{Label: "Pause", Run: a.onPause, Checked: func() bool { return a.currentSettings().Paused }},
		{Label: "Start at sign-in", Run: a.onAutoStart, Checked: win.AutoStartEnabled},
		{},
		{Label: "Quit", Run: a.tray.Quit},
	}
	return a
}

// loadSettings reports whether this is the first run.
func (a *app) loadSettings() bool {
	set, err := a.store.LoadSettings()
	a.settings = set
	if errors.Is(err, os.ErrNotExist) {
		if err := a.store.SaveSettings(set); err != nil {
			log.Print(err)
		}
		return true
	} else if err != nil {
		log.Printf("using default settings: %v", err)
	}
	return false
}

// reloadSettings picks up changes made in the settings window.
func (a *app) reloadSettings() {
	a.mu.Lock()
	set, err := a.store.LoadSettings()
	pauseChanged := err == nil && set.Paused != a.settings.Paused
	if err == nil {
		a.settings = set
	}
	a.mu.Unlock()
	if pauseChanged {
		a.pauseChanged(set.Paused)
	}
	if err != nil {
		log.Printf("keeping the current settings: %v", err)
		return
	}
	log.Printf("settings changed (start at sign-in: %v)", win.AutoStartEnabled())
	select {
	case a.wake <- struct{}{}:
	default:
	}
}

// openWindow starts the settings window as a separate process.
func (a *app) openWindow(view string) {
	args := []string{"--view", view}
	if a.dataFlag != "" {
		args = append(args, "--data", a.dataFlag)
	}
	exe, err := instance.Sibling(instance.UIExe)
	if err == nil {
		cmd := exec.Command(exe, args...)
		if err = cmd.Start(); err == nil {
			go cmd.Wait()
			return
		}
	}
	log.Print(err)
	a.tell("Couldn't open the window", err.Error())
}

func (a *app) currentSettings() core.Settings {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.settings
}

func tip(paused bool) string {
	if paused {
		return "Afterboot (paused)"
	}
	return "Afterboot"
}

func (a *app) run(autostart bool) error {
	log.Printf("started (by Windows: %v, start at sign-in: %v); signed in at %s", autostart, win.AutoStartEnabled(), time.Unix(0, int64(a.session)).Format(time.DateTime))
	if err := a.store.PromoteOldSession(a.session); err != nil {
		log.Printf("couldn't use the last automatic snapshot: %v", err)
	}
	a.tray.Tip = tip(a.currentSettings().Paused)
	a.busy.Lock()
	return a.tray.Run(func() { go a.background(autostart) })
}

// background restores the last session if needed, then saves snapshots until exit.
func (a *app) background(autostart bool) {
	a.restoreAfterSignIn(autostart)
	if err := a.store.SetHandled(a.session); err != nil {
		log.Print(err)
	}
	a.settled.Store(true)
	a.busy.Unlock()
	for {
		a.autoSave("automatic")
		last := time.Now()
		for due := false; !due; {
			next := last.Add(time.Duration(a.currentSettings().SnapshotMinutes) * time.Minute)
			select {
			case <-time.After(time.Until(next)):
				due = true
			case <-a.wake:
			}
		}
	}
}

func (a *app) restoreAfterSignIn(autostart bool) {
	point, err := a.store.LoadRestorePoint()
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Print(err)
		}
		return
	}
	set := a.currentSettings()
	if ok, why := core.ShouldAutoRestore(set, point, a.session, a.store.Handled()); !ok {
		log.Printf("no automatic restore: %s", why)
		return
	}
	asked := false
	if autostart {
		delay := time.Duration(set.BootDelaySeconds) * time.Second
		if win.WindowsRestartsApps() {
			// Let Windows reopen its share first, so nothing opens twice.
			log.Print("Windows is set to restart apps; waiting longer for them")
			delay += 15 * time.Second
		}
		a.waiting.Store(true)
		select {
		case <-time.After(delay):
		case <-a.restoreNow:
			asked = true
		}
		a.waiting.Store(false)
	}
	if set = a.currentSettings(); set.Paused && !asked {
		log.Print("no automatic restore: paused during the delay")
		return
	}
	launches := 0
	for _, s := range core.Plan(point.Windows, win.OpenWindows(), set.Apps) {
		if s.Action == core.ActionLaunch {
			launches++
		}
	}
	if set.ShowCountdown && !asked && launches > 0 {
		ok, err := dialog.Countdown(launches, set.CountdownSeconds)
		if err != nil {
			log.Printf("restoring without a countdown: %v", err)
		} else if !ok {
			log.Print("restore cancelled")
			a.tell("Restore cancelled", "You can still choose Restore now from the menu.")
			return
		}
	}
	res := a.restore(point)
	for _, r := range res {
		if !r.OK {
			a.showResult(res)
			return
		}
	}
}

// autoSave updates the current snapshot unless that would replace it with something worse.
func (a *app) autoSave(kind string) {
	a.saveMu.Lock()
	defer a.saveMu.Unlock()
	if !a.settled.Load() || a.currentSettings().Paused || (a.shutdown.Load() && kind != "final") {
		return
	}
	start := time.Now()
	snap := a.capture()
	if a.shutdown.Load() && kind != "final" {
		return // apps may have been closing while we looked
	}
	if err := a.store.SaveCurrent(snap); err != nil {
		log.Printf("%s snapshot failed: %v", kind, err)
		return
	}
	log.Printf("%s snapshot: %d windows in %v", kind, len(snap.Windows), time.Since(start).Round(time.Millisecond))
}

// onShutdown runs while Windows waits for us, so it has a strict time limit.
func (a *app) onShutdown() {
	a.shutdown.Store(true)
	log.Print("Windows is shutting down, restarting or signing out")
	done := make(chan struct{})
	go func() {
		a.autoSave("final")
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		log.Print("final snapshot took too long; keeping the previous one")
	}
}

func (a *app) capture() core.Snapshot {
	list := win.OpenWindows()
	if list == nil {
		list = []core.Window{}
	}
	return core.Snapshot{Version: core.SnapshotVersion, SavedAt: time.Now(), Session: a.session, Windows: list}
}

func (a *app) restore(point core.Snapshot) []restore.Result {
	r := restore.Runner{
		Open:   win.OpenWindows,
		Rules:  a.currentSettings().Apps,
		Launch: win.Launch,
		Place: func(handle uintptr, p core.Placement) error {
			err := win.Place(handle, p)
			if err != nil {
				log.Printf("couldn't position a window: %v", err)
			}
			return err
		},
		Timeout: 60 * time.Second, Poll: 250 * time.Millisecond,
		Loose: 3 * time.Second, Settle: 15 * time.Second, Extra: 6 * time.Second, Recheck: 1500 * time.Millisecond,
	}
	res := r.Run(point.Windows)
	log.Printf("restore finished: %s\n%s", restore.Summary(res), restore.Report(res))
	return res
}

// tryBusy explains itself if something else is in progress.
func (a *app) tryBusy() bool {
	if a.busy.TryLock() {
		return true
	}
	a.tray.Notify("Afterboot is busy", "It's still restoring or saving. Try again in a moment.")
	return false
}

// onSave saves what Restore now will reopen. Without announce, only problems are
// shown, because the settings window reports success itself.
func (a *app) onSave(announce bool) {
	if !a.tryBusy() {
		return
	}
	defer a.busy.Unlock()
	snap := a.capture()
	if err := a.store.SaveRestorePoint(snap); err != nil {
		log.Print(err)
		a.tell("Couldn't save the snapshot", err.Error())
		return
	}
	log.Printf("saved by hand: %d windows", len(snap.Windows))
	a.autoSave("automatic") // so what comes back after a restart is up to date too
	if !announce {
		return
	}
	a.tell("Snapshot saved", fmt.Sprintf("Windows remembered: %d. Restore now will reopen them.", len(snap.Windows)))
}

func (a *app) onRestore() {
	if a.waiting.Load() {
		select {
		case a.restoreNow <- struct{}{}:
		default:
		}
		return
	}
	if !a.tryBusy() {
		return
	}
	defer a.busy.Unlock()
	point, err := a.store.LoadRestorePoint()
	if errors.Is(err, os.ErrNotExist) {
		a.tell("Nothing to restore yet", "Choose Save snapshot now first.")
		return
	} else if err != nil {
		log.Print(err)
		a.tell("Couldn't restore", err.Error())
		return
	}
	a.showResult(a.restore(point))
}

func (a *app) onPause() {
	a.mu.Lock()
	a.settings.Paused = !a.settings.Paused
	set := a.settings
	err := a.store.SaveSettings(set)
	a.mu.Unlock()
	a.pauseChanged(set.Paused)
	if err != nil {
		log.Print(err)
		a.tell("Couldn't save that setting", err.Error())
	}
}

func (a *app) pauseChanged(paused bool) {
	a.tray.SetTip(tip(paused))
	log.Printf("paused: %v", paused)
	if !paused {
		go a.autoSave("automatic")
	}
}

func (a *app) onAutoStart() {
	if err := win.SetAutoStart(!win.AutoStartEnabled()); err != nil {
		log.Print(err)
		a.tell("Couldn't change start at sign-in", err.Error())
	}
}

func (a *app) showResult(res []restore.Result) {
	var admin []core.Step
	for _, r := range res {
		if r.Admin != nil {
			admin = append(admin, *r.Admin)
		}
	}
	a.setReport(restore.Report(res), admin)
	a.tray.Notify("Restore finished", restore.Summary(res))
}

// tell shows a notification and uses the same text if it is clicked.
func (a *app) tell(title, text string) {
	a.setReport(title+"\n"+text, nil)
	a.tray.Notify(title, text)
}

func (a *app) setReport(s string, admin []core.Step) {
	a.mu.Lock()
	a.report, a.admin = s, admin
	a.mu.Unlock()
}

func (a *app) showReport() {
	a.mu.Lock()
	s, admin := a.report, a.admin
	a.mu.Unlock()
	if s == "" {
		return
	}
	var labels []string
	for _, step := range admin {
		labels = append(labels, "Open "+step.Window.Name()+" as administrator")
	}
	err := dialog.Report(s, labels, func(i int) bool {
		err := win.LaunchAsAdmin(admin[i])
		if err != nil {
			log.Printf("couldn't open %s as administrator: %v", admin[i].Window.Name(), err)
		}
		return err == nil
	})
	if err != nil {
		log.Print(err)
		messageBox(s)
	}
}
