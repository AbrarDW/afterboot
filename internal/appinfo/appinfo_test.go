package appinfo

import (
	"encoding/base64"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExplorer(t *testing.T) {
	exe := filepath.Join(os.Getenv("WINDIR"), "explorer.exe")
	if got := Name(exe); got == "" {
		t.Error("no name for File Explorer")
	}
	url, err := Icon(exe)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := strings.CutPrefix(url, "data:image/png;base64,")
	img, err := png.Decode(base64.NewDecoder(base64.StdEncoding, strings.NewReader(data)))
	if err != nil || img.Bounds().Dx() != 64 {
		t.Fatalf("not a 64 pixel icon: %v", err)
	}
	if _, _, _, corner := img.At(0, 0).RGBA(); corner != 0 {
		t.Error("the icon lost its transparency")
	}
	if _, _, _, middle := img.At(32, 32).RGBA(); middle == 0 {
		t.Error("the icon is empty")
	}
}

func TestMissingProgram(t *testing.T) {
	if _, err := Icon(`C:\no such\program.exe`); err == nil || Name(`C:\no such\program.exe`) != "" {
		t.Error("expected nothing for a missing program")
	}
}
