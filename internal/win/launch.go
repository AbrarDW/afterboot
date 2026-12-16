package win

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"

	"afterboot/internal/core"
)

// Launch starts a program with its arguments exactly as they were recorded.
// It calls CreateProcess directly because os/exec replaces a console program's
// input and output, which makes cmd.exe exit at once.
func Launch(exe, args string) error {
	if _, err := os.Stat(exe); errors.Is(err, os.ErrNotExist) {
		return errors.New("the program is no longer at " + exe)
	}
	if core.IsShell(exe) {
		// Windows may open a bare shell inside Windows Terminal. Only classic
		// console windows are recorded as shells, so ask for one explicitly.
		system, err := windows.GetSystemDirectory()
		if err != nil {
			return err
		}
		args = strings.TrimSpace(`"` + exe + `" ` + args)
		exe = filepath.Join(system, "conhost.exe")
	}
	app, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return err
	}
	line := `"` + exe + `"`
	if args != "" {
		line += " " + args
	}
	cmd, err := windows.UTF16PtrFromString(line)
	if err != nil {
		return err
	}
	dir, err := windows.UTF16PtrFromString(filepath.Dir(exe))
	if err != nil {
		return err
	}
	si := windows.StartupInfo{}
	si.Cb = uint32(unsafe.Sizeof(si))
	var pi windows.ProcessInformation
	err = windows.CreateProcess(app, cmd, nil, nil, false, windows.CREATE_NEW_CONSOLE, nil, dir, &si, &pi)
	switch {
	case errors.Is(err, windows.ERROR_ELEVATION_REQUIRED):
		return errors.New("needs administrator rights; open it yourself")
	case err != nil:
		return err
	}
	windows.CloseHandle(pi.Thread)
	windows.CloseHandle(pi.Process)
	return nil
}
