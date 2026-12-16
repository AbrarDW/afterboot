package restore

import (
	"errors"
	"strings"
	"testing"
	"time"

	"afterboot/internal/core"
)

func TestRun(t *testing.T) {
	desktop := func(exe string) core.Window { return core.Window{Exe: exe, Kind: core.KindDesktop} }
	polls := 0
	var open []core.Window
	r := Runner{
		Timeout: 50 * time.Millisecond, Poll: time.Millisecond,
		Open: func() []core.Window {
			if polls++; polls > 4 { // slow.exe takes a few polls to show up
				return append(open, desktop(`C:\SLOW.exe`))
			}
			return open
		},
		Launch: func(exe, _ string) error {
			if exe == `C:\gone.exe` {
				return errors.New("gone")
			}
			return nil
		},
	}
	res := r.Run([]core.Window{desktop(`C:\slow.exe`), desktop(`C:\gone.exe`), desktop(`C:\silent.exe`)})
	for i, want := range []string{"reopened", "failed", "no window seen"} {
		if res[i].Status != want {
			t.Errorf("%s = %q, want %q", res[i].Name, res[i].Status, want)
		}
	}
	if s := Summary(res); !strings.HasPrefix(s, "1 reopened, 0 already open, 2 not restored") {
		t.Error(s)
	}
	if rep := Report(res); strings.Index(rep, "gone") > strings.Index(rep, "slow") {
		t.Errorf("problems should come first:\n%s", rep)
	}
}
