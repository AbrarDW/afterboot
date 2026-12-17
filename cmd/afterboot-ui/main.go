// Afterboot-ui is the settings window. It is a separate program because the
// browser engine's support code would triple the tray app's memory use.
package main

import (
	"flag"
	"io/fs"
	"os"
	"strings"

	"golang.org/x/sys/windows"

	"afterboot/frontend"
	"afterboot/internal/instance"
	"afterboot/internal/storage"
	"afterboot/internal/ui"
)

//go:generate go run github.com/tc-hib/go-winres@v0.3.3 make --arch amd64

func main() {
	dir := flag.String("data", "", "use this folder for Afterboot's files (for testing)")
	view := flag.String("view", "desktop", "where to start: "+strings.Join(ui.Views, ", "))
	flag.Parse()
	if err := run(*dir, *view); err != nil {
		text, _ := windows.UTF16PtrFromString("Couldn't open the window: " + err.Error())
		title, _ := windows.UTF16PtrFromString("Afterboot")
		windows.MessageBox(0, text, title, windows.MB_OK|windows.MB_ICONERROR|windows.MB_SETFOREGROUND)
		os.Exit(1)
	}
}

func run(dataFlag, view string) error {
	dir := dataFlag
	if dir == "" {
		d, err := storage.DefaultDir()
		if err != nil {
			return err
		}
		dir = d
	}
	files, err := fs.Sub(frontend.Files, "dist")
	if err != nil {
		return err
	}
	name := instance.Name(dataFlag)
	return ui.Run(storage.Store{Dir: dir}, files, view, strings.ReplaceAll(name, `\`, "-"), func(message string) bool { return instance.Send(name, message) })
}
