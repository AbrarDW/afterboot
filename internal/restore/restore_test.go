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
		Place: func(uintptr, core.Placement) error { return nil },
		Launch: func(s core.Step) error {
			if s.Window.Exe == `C:\gone.exe` {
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

// A splash screen appears first, then the real window, which later moves itself.
func TestPositionsAfterSplash(t *testing.T) {
	saved := core.Window{Exe: `C:\a.exe`, Kind: core.KindDesktop, Class: "Main", TitleID: "doc",
		Placement: &core.Placement{State: core.StateNormal, Rect: core.Rect{Left: 10, Right: 20}}}
	polls := 0
	placed := map[uintptr]int{}
	r := Runner{
		Timeout: time.Second, Poll: time.Millisecond, Extra: 5 * time.Millisecond, Loose: 20 * time.Millisecond, Settle: time.Second,
		Open: func() []core.Window {
			polls++
			w := core.Window{Exe: `C:\a.exe`, Kind: core.KindDesktop}
			switch {
			case polls < 2:
				return nil
			case polls < 5:
				w.Handle, w.Class = 1, "Splash"
			default:
				w.Handle, w.Class = 2, "Main"
			}
			return []core.Window{w}
		},
		Launch: func(core.Step) error { return nil },
		Place:  func(h uintptr, _ core.Placement) error { placed[h]++; return nil },
	}
	res := r.Run([]core.Window{saved})
	if !res[0].OK {
		t.Errorf("%+v", res)
	}
	if placed[1] != 0 || placed[2] != 2 {
		t.Errorf("want only the main window placed, then checked again: %v", placed)
	}
}

func TestOpenMore(t *testing.T) {
	for _, c := range []struct {
		name                   string
		perLaunch, most        int
		saved, launches, opens int
	}{
		{"one window per launch", 1, 99, 3, 3, 3},
		{"only ever one window", 1, 1, 3, 2, 1},
		{"brings back its own windows", 3, 3, 3, 1, 3},
	} {
		launches, open := 0, 0
		r := Runner{
			Timeout: time.Second, Poll: time.Millisecond, Extra: 5 * time.Millisecond,
			Open: func() []core.Window {
				var out []core.Window
				for i := range open {
					out = append(out, core.Window{Exe: `C:\a.exe`, Kind: core.KindDesktop, Class: "Main", Handle: uintptr(i + 1)})
				}
				return out
			},
			Launch: func(core.Step) error { launches++; open = min(open+c.perLaunch, c.most); return nil },
			Place:  func(uintptr, core.Placement) error { return nil },
		}
		var saved []core.Window
		for range c.saved {
			saved = append(saved, core.Window{Exe: `C:\a.exe`, Kind: core.KindDesktop, Class: "Main"})
		}
		r.Run(saved)
		if launches != c.launches || open != c.opens {
			t.Errorf("%s: %d launches and %d windows, want %d and %d", c.name, launches, open, c.launches, c.opens)
		}
	}
}
