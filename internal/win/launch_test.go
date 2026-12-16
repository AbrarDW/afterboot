package win

import (
	"reflect"
	"strings"
	"testing"

	"afterboot/internal/core"
)

func TestLaunchMissing(t *testing.T) {
	for name, w := range map[string]core.Window{
		"program": {Kind: core.KindDesktop, Exe: `C:\Nowhere\gone.exe`},
		"shell":   {Kind: core.KindConsole, Exe: `C:\Nowhere\cmd.exe`},
		"folder":  {Kind: core.KindExplorer, Folders: []core.Folder{{Path: `C:\Nowhere`}}},
		"app":     {Kind: core.KindPackaged, AppID: "Afterboot.Nowhere_0000000000000!App"},
	} {
		err := Launch(core.Step{Window: w})
		if err == nil || !(strings.Contains(err.Error(), "no longer at") || strings.Contains(err.Error(), "uninstalled")) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

func TestFolderArgument(t *testing.T) {
	for path, want := range map[string]string{
		`C:\My Files`: `"C:\My Files"`,
		`C:\`:         `C:\`,
		`::{20D04FE0-3AEA-1069-A2D8-08002B30309D}`: `shell:::{20D04FE0-3AEA-1069-A2D8-08002B30309D}`,
	} {
		if got := folderArgument(path); got != want {
			t.Errorf("%s: got %s", path, got)
		}
	}
}

func TestVisibleFirst(t *testing.T) {
	a, b, c := core.Folder{Name: "Music"}, core.Folder{Name: "Down"}, core.Folder{Name: "Downloads"}
	got := visibleFirst([]core.Folder{a, b, c}, "Downloads and 2 more tabs - File Explorer")
	if !reflect.DeepEqual(got, []core.Folder{c, a, b}) {
		t.Errorf("got %v", got)
	}
}
