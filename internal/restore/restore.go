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
	Launch  func(exe, args string) error
	Timeout time.Duration // how long to wait for windows to appear
	Poll    time.Duration
}

func (r Runner) Run(saved []core.Window) []Result {
	steps := core.Plan(saved, r.Open())
	results := make([]Result, len(steps))
	waiting := map[int]bool{}
	for i, s := range steps {
		results[i] = Result{Name: s.Name, Status: string(s.Action), Detail: s.Reason, OK: s.Action == core.ActionAlreadyOpen}
		if s.Action != core.ActionLaunch {
			continue
		}
		if err := r.Launch(s.Exe, s.Args); err != nil {
			results[i].Status, results[i].Detail = "failed", err.Error()
			continue
		}
		waiting[i] = true
	}
	for deadline := time.Now().Add(r.Timeout); len(waiting) > 0; {
		open := map[string]bool{}
		for _, w := range r.Open() {
			open[strings.ToLower(w.Exe)] = true
		}
		for i := range waiting {
			if open[strings.ToLower(steps[i].Exe)] {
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
	}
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
