// Afterboot remembers your open apps and reopens them.
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"golang.org/x/sys/windows"

	"afterboot/internal/core"
	"afterboot/internal/restore"
	"afterboot/internal/storage"
	"afterboot/internal/tray"
	"afterboot/internal/win"
)

type app struct {
	store storage.Store
	tray  *tray.Tray
	busy  sync.Mutex // held during a save or restore

	reportMu sync.Mutex
	report   string
}

func main() {
	dir := flag.String("data", "", "folder for Afterboot's files")
	save := flag.Bool("save", false, "save a snapshot and exit")
	doRestore := flag.Bool("restore", false, "restore the snapshot and exit")
	flag.Parse()
	if err := run(*dir, *save, *doRestore); err != nil {
		log.Print(err)
		fmt.Fprintln(os.Stderr, err)
		messageBox(err.Error())
		os.Exit(1)
	}
}

func run(dir string, save, doRestore bool) error {
	if dir == "" {
		d, err := storage.DefaultDir()
		if err != nil {
			return err
		}
		dir = d
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(dir, "afterboot.log"), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	log.SetOutput(f)

	a := &app{store: storage.Store{Dir: dir}}
	if save || doRestore {
		if save {
			n, err := a.save()
			if err != nil {
				return err
			}
			fmt.Printf("saved %d windows\n", n)
		}
		if doRestore {
			res, err := a.restore()
			if err != nil {
				return err
			}
			fmt.Println(restore.Summary(res))
			fmt.Print(restore.Report(res))
		}
		return nil
	}

	name, _ := windows.UTF16PtrFromString(`Local\AfterbootTray`)
	mutex, err := windows.CreateMutex(nil, false, name)
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		return errors.New("Afterboot is already running. Look for its icon near the clock.")
	} else if err != nil {
		return err
	}
	defer windows.CloseHandle(mutex)

	a.tray = &tray.Tray{Tip: "Afterboot", OnBalloonClick: func() { go a.showReport() }}
	a.tray.Items = []tray.Item{
		{Label: "Restore now", Run: func() { go a.onRestore() }},
		{Label: "Save snapshot now", Run: func() { go a.onSave() }},
		{},
		{Label: "Quit", Run: a.tray.Quit},
	}
	return a.tray.Run(nil)
}

func (a *app) save() (int, error) {
	list := win.OpenWindows()
	if list == nil {
		list = []core.Window{}
	}
	err := a.store.SaveSnapshot(core.Snapshot{Version: core.SnapshotVersion, SavedAt: time.Now(), Windows: list})
	return len(list), err
}

func (a *app) restore() ([]restore.Result, error) {
	snap, err := a.store.LoadSnapshot()
	if errors.Is(err, os.ErrNotExist) {
		return nil, errors.New("There is no snapshot yet. Choose Save snapshot now first.")
	} else if err != nil {
		return nil, err
	}
	r := restore.Runner{Open: win.OpenWindows, Launch: win.Launch, Timeout: 60 * time.Second, Poll: 500 * time.Millisecond}
	res := r.Run(snap.Windows)
	log.Printf("restore finished: %s\n%s", restore.Summary(res), restore.Report(res))
	return res, nil
}

func (a *app) onSave() {
	if !a.busy.TryLock() {
		a.tell("Still working on the last request.", "")
		return
	}
	defer a.busy.Unlock()
	n, err := a.save()
	if err != nil {
		log.Print(err)
		a.tell("Couldn't save the snapshot", err.Error())
		return
	}
	log.Printf("saved %d windows", n)
	a.tell("Snapshot saved", fmt.Sprintf("%d windows remembered.", n))
}

func (a *app) onRestore() {
	if !a.busy.TryLock() {
		a.tell("Still working on the last request.", "")
		return
	}
	defer a.busy.Unlock()
	res, err := a.restore()
	if err != nil {
		log.Print(err)
		a.tell("Couldn't restore", err.Error())
		return
	}
	a.setReport(restore.Report(res))
	a.tray.Notify("Restore finished", restore.Summary(res))
}

// tell shows a notification and uses the same text if it is clicked.
func (a *app) tell(title, text string) {
	a.setReport(title + "\n" + text)
	if text == "" {
		title, text = "Afterboot", title
	}
	a.tray.Notify(title, text)
}

func (a *app) setReport(s string) {
	a.reportMu.Lock()
	a.report = s
	a.reportMu.Unlock()
}

func (a *app) showReport() {
	a.reportMu.Lock()
	s := a.report
	a.reportMu.Unlock()
	messageBox(s)
}

func messageBox(text string) {
	t, err := windows.UTF16PtrFromString(text)
	if err != nil {
		return
	}
	c, _ := windows.UTF16PtrFromString("Afterboot")
	windows.MessageBox(0, t, c, windows.MB_OK|windows.MB_SETFOREGROUND)
}
