package restore

import (
	"afterboot/internal/core"
)

// placer remembers which open window stands in for each saved one.
type placer struct {
	saved   []core.Window
	matched []uintptr // open window for each saved one, or 0
	place   func(handle uintptr, p core.Placement) error
}

func newPlacer(saved []core.Window, rules core.Rules, place func(uintptr, core.Placement) error) *placer {
	p := &placer{place: place}
	for _, w := range saved {
		if w.Placement != nil && !w.Elevated && !core.Excluded(w) && rules.For(w) != core.RuleNever {
			p.saved = append(p.saved, w)
		}
	}
	p.matched = make([]uintptr, len(p.saved))
	return p
}

// pass positions windows that have appeared since the last pass.
func (p *placer) pass(open []core.Window, strict bool) {
	present := map[uintptr]bool{}
	for _, w := range open {
		present[w.Handle] = true
	}
	taken := map[uintptr]bool{}
	var todo []int
	var wanted []core.Window
	for i, h := range p.matched {
		if h != 0 && present[h] {
			taken[h] = true
			continue
		}
		p.matched[i] = 0 // not seen yet, or it was a splash screen that closed
		todo = append(todo, i)
		wanted = append(wanted, p.saved[i])
	}
	for k, j := range core.Match(wanted, open, taken, strict) {
		// Windows doesn't let a normal app move an administrator's window.
		if j < 0 || open[j].Elevated {
			continue
		}
		i := todo[k]
		p.matched[i] = open[j].Handle
		p.place(open[j].Handle, *p.saved[i].Placement)
	}
}

// again corrects windows that moved themselves after opening.
func (p *placer) again() {
	for i, h := range p.matched {
		if h != 0 {
			p.place(h, *p.saved[i].Placement)
		}
	}
}

// missing reports whether a window of something we launched is still to come.
func (p *placer) missing(launched map[string]bool) bool {
	for i, w := range p.saved {
		if p.matched[i] == 0 && launched[core.Key(w)] {
			return true
		}
	}
	return false
}
