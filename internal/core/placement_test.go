package core

import (
	"reflect"
	"testing"
)

func TestFit(t *testing.T) {
	main := Monitor{ID: "main", Work: Rect{0, 0, 1920, 1040}, Primary: true}
	side := Monitor{ID: "side", Work: Rect{1920, 0, 4480, 1400}}
	on := func(m Monitor, r Rect) Placement {
		return Placement{State: StateNormal, Rect: r, MonitorID: m.ID, MonitorWork: m.Work}
	}
	maxed := func(p Placement) Placement { p.State = StateMaximized; return p }
	for _, c := range []struct {
		name     string
		p        Placement
		monitors []Monitor
		want     Rect
	}{
		{"unchanged, even with the invisible border of a snapped window",
			on(main, Rect{-7, 0, 967, 1047}), []Monitor{main, side}, Rect{-7, 0, 967, 1047}},
		{"second screen missing: same spot on the main one",
			on(side, Rect{2020, 100, 2820, 700}), []Monitor{main}, Rect{100, 100, 900, 700}},
		{"second screen missing and too big: shrunk to fit",
			on(side, Rect{1920, 0, 4480, 1400}), []Monitor{main}, Rect{0, 0, 1920, 1040}},
		{"second screen missing: pulled back from the edge",
			on(side, Rect{4080, 1000, 4480, 1400}), []Monitor{main}, Rect{1520, 640, 1920, 1040}},
		{"screens rearranged: follows the screen",
			on(side, Rect{2020, 100, 2820, 700}), []Monitor{main, {ID: "side", Work: Rect{-2560, 0, 0, 1400}}}, Rect{-2460, 100, -1660, 700}},
		{"same screen, new ID",
			on(side, Rect{2020, 100, 2820, 700}), []Monitor{main, {ID: "other port", Work: side.Work}}, Rect{2020, 100, 2820, 700}},
		{"maximized on the side screen but its normal position is on the main one",
			maxed(on(side, Rect{100, 100, 900, 700})), []Monitor{main, side}, Rect{1920, 100, 2720, 700}},
		{"no monitors reported", on(main, Rect{1, 2, 3, 4}), nil, Rect{1, 2, 3, 4}},
	} {
		if got := Fit(c.p, c.monitors); got.Rect != c.want || got.State != c.p.State {
			t.Errorf("%s: got %+v, want %+v", c.name, got.Rect, c.want)
		}
	}
}

func TestMatch(t *testing.T) {
	win := func(h uintptr, exe, class, title string) Window {
		return Window{Handle: h, Kind: KindDesktop, Exe: exe, Class: class, TitleID: title}
	}
	saved := []Window{
		win(0, `C:\a.exe`, "Main", "one"),
		win(0, `C:\a.exe`, "Main", "two"),
		win(0, `C:\b.exe`, "Main", "one"),
	}
	open := []Window{
		win(1, `C:\a.exe`, "Splash", "loading"),
		win(2, `C:\A.exe`, "Main", "two"),
		win(3, `C:\a.exe`, "Main", "renamed"),
	}
	if got := Match(saved, open, nil, true); !reflect.DeepEqual(got, []int{2, 1, -1}) {
		t.Errorf("titles decide, splash ignored: %v", got)
	}
	if got := Match(saved, open, map[uintptr]bool{3: true}, true); !reflect.DeepEqual(got, []int{-1, 1, -1}) {
		t.Errorf("taken window reused, or splash accepted: %v", got)
	}
	if got := Match(saved, open, map[uintptr]bool{3: true}, false); !reflect.DeepEqual(got, []int{0, 1, -1}) {
		t.Errorf("loose pass should accept another type: %v", got)
	}
}

func TestExpandTabs(t *testing.T) {
	w := Window{Kind: KindExplorer, Handle: 7, Folders: []Folder{{`C:\a`, "a"}, {`C:\b`, "b"}},
		Placement: &Placement{State: StateNormal, Rect: Rect{0, 0, 100, 100}}}
	got := Expand([]Window{w})
	if len(got) != 2 || got[0].Placement.Rect != (Rect{0, 0, 100, 100}) || got[1].Placement.Rect != (Rect{30, 30, 130, 130}) {
		t.Fatalf("%+v", got)
	}
	if !reflect.DeepEqual(Expand(got), got) {
		t.Error("expanding twice changed something")
	}
	// Both tabs are still in one open window, so only one of them may move it.
	if pairs := Match(got, Expand([]Window{w}), nil, true); pairs[0] != 0 || pairs[1] != -1 {
		t.Errorf("pairs = %v", pairs)
	}
}
