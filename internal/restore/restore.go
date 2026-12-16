// Package restore carries out a restore plan and reports what happened.
package restore

import (
	"fmt"
	"strings"
	"time"

	"afterboot/internal/core"
)

type Result struct {
	Name   string
	Status string
	Detail string
	OK     bool
}

type Runner struct {
	Open    func() []core.Window
	Launch  func(core.Step) error
	Place   func(handle uintptr, p core.Placement) error
	Timeout time.Duration // how long to wait for apps to appear
	Poll    time.Duration
	// Once every app has appeared, Loose is how long to hold out for windows of
	// exactly the saved type, and Settle how long to wait for the rest.
	Loose, Settle time.Duration
	Recheck       time.Duration // pause before correcting windows that moved themselves
}

func (r Runner) open() []core.Window { return core.Expand(r.Open()) }

func (r Runner) Run(saved []core.Window) []Result {
	saved = core.Expand(saved)
	open := r.open()
	steps := core.Plan(saved, open)
	placer := newPlacer(saved, r.Place)
	placer.pass(open, true)
	launched := map[string]bool{}
	results := make([]Result, len(steps))
	waiting := map[int]bool{}
	for i, s := range steps {
		results[i] = Result{Name: s.Window.Name(), Status: string(s.Action), Detail: s.Reason, OK: s.Action == core.ActionAlreadyOpen}
		if s.Action != core.ActionLaunch {
			continue
		}
		if err := r.Launch(s); err != nil {
			results[i].Status, results[i].Detail = "failed", err.Error()
			continue
		}
		waiting[i] = true
		launched[core.Key(s.Window)] = true
	}
	for deadline := time.Now().Add(r.Timeout); len(waiting) > 0; {
		open := r.open()
		placer.pass(open, true)
		running := map[string]bool{}
		for _, w := range open {
			running[core.Key(w)] = true
		}
		for i := range waiting {
			if running[core.Key(steps[i].Window)] {
				results[i].Status, results[i].OK = "reopened", true
				delete(waiting, i)
			}
		}
		if len(waiting) == 0 || time.Now().After(deadline) {
			break
		}
		time.Sleep(r.Poll)
	}
	for i := range waiting {
		results[i].Status, results[i].Detail = "no window seen", "started, but no window appeared in time"
		delete(launched, core.Key(steps[i].Window))
	}

	// Later windows of the same apps, and main windows that follow a splash screen.
	for start := time.Now(); ; time.Sleep(r.Poll) {
		waited := time.Since(start)
		placer.pass(r.open(), waited < r.Loose)
		if !placer.missing(launched) || waited >= r.Settle {
			break
		}
	}
	time.Sleep(r.Recheck)
	placer.pass(r.open(), false)
	placer.again()
	return results
}

// Summary is one line for the notification.
func Summary(results []Result) string {
	reopened, already, attention := 0, 0, 0
	for _, r := range results {
		switch {
		case r.Status == "reopened":
			reopened++
		case r.OK:
			already++
		default:
			attention++
		}
	}
	s := fmt.Sprintf("%d reopened, %d already open", reopened, already)
	if attention > 0 {
		s += fmt.Sprintf(", %d not restored. Click for details.", attention)
	}
	return s
}

// Report lists every app, problems first.
func Report(results []Result) string {
	if len(results) == 0 {
		return "There was nothing to restore."
	}
	var problems, fine strings.Builder
	for _, r := range results {
		line := r.Name + ": " + r.Status
		if r.Detail != "" {
			line += " (" + r.Detail + ")"
		}
		if r.OK {
			fine.WriteString(line + "\n")
		} else {
			problems.WriteString(line + "\n")
		}
	}
	var parts []string
	if problems.Len() > 0 {
		parts = append(parts, "Not restored:\n"+problems.String())
	}
	if fine.Len() > 0 {
		parts = append(parts, "OK:\n"+fine.String())
	}
	return strings.Join(parts, "\n")
}
