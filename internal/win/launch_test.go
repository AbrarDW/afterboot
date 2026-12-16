package win

import (
	"strings"
	"testing"
)

func TestLaunchMissingProgram(t *testing.T) {
	for _, exe := range []string{`C:\Nowhere\gone.exe`, `C:\Nowhere\cmd.exe`} {
		if err := Launch(exe, ""); err == nil || !strings.Contains(err.Error(), "no longer at") {
			t.Errorf("%s: got %v", exe, err)
		}
	}
}
