// Afterboot remembers your open apps and reopens them after you sign in.
package main

import (
	"errors"
	"flag"
	"log"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"

	"afterboot/internal/instance"
	"afterboot/internal/storage"
	"afterboot/internal/win"
)

//go:generate go run github.com/tc-hib/go-winres@v0.3.3 make --arch amd64

func main() {
	dir := flag.String("data", "", "use this folder for Afterboot's files (for testing)")
	autostart := flag.Bool("autostart", false, "started by Windows at sign-in")
	quit := flag.Bool("quit", false, "close the copy running from this folder, for the installer")
	flag.Parse()
	if *quit {
		if err := win.CloseSiblings(instance.TrayExe, instance.UIExe); err != nil {
			os.Exit(1)
		}
		return
	}
	if err := run(*dir, *autostart); err != nil {
		log.Print(err)
		messageBox(err.Error())
		os.Exit(1)
	}
}

func run(dir string, autostart bool) error {
	testing, dataFlag := dir != "", dir
	if !testing {
		d, err := storage.DefaultDir()
		if err != nil {
			return err
		}
		dir = d
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	instanceName := instance.Name(dataFlag)
	name, err := windows.UTF16PtrFromString(instanceName)
	if err != nil {
		return err
	}
	mutex, err := windows.CreateMutex(nil, false, name)
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		return errors.New("Afterboot is already running. Look for its icon near the clock.")
	} else if err != nil {
		return err
	}
	defer windows.CloseHandle(mutex)

	f, err := openLog(filepath.Join(dir, "afterboot.log"))
	if err != nil {
		return err
	}
	defer f.Close()
	log.SetOutput(f)

	a := newApp(storage.Store{Dir: dir}, win.CurrentSession())
	a.dataFlag = dataFlag
	if err := instance.WatchSettings(instanceName, a.reloadSettings); err != nil {
		log.Printf("settings changes will need a restart of Afterboot: %v", err)
	}
	firstRun := a.loadSettings()
	if firstRun && !testing {
		if err := win.SetAutoStart(true); err != nil {
			log.Printf("couldn't turn on start at sign-in: %v", err)
		}
	}
	return a.run(autostart)
}

// openLog keeps earlier sign-ins in the log, which is where shutdown problems show up.
func openLog(path string) (*os.File, error) {
	if info, err := os.Stat(path); err == nil && info.Size() > 1<<20 {
		os.Rename(path, path+".old")
	}
	return os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
}

func messageBox(text string) {
	t, err := windows.UTF16PtrFromString(text)
	if err != nil {
		return
	}
	c, _ := windows.UTF16PtrFromString("Afterboot")
	windows.MessageBox(0, t, c, windows.MB_OK|windows.MB_SETFOREGROUND)
}
