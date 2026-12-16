package core

import "strings"

type Action string

const (
	ActionLaunch       Action = "launch"
	ActionAlreadyOpen  Action = "already open"
	ActionAdmin        Action = "needs administrator"
	ActionNotSupported Action = "not supported yet"
	ActionSkip         Action = "skipped"
)

type Step struct {
	Action Action
	Name   string
	Exe    string
	Args   string
	Reason string
}

func appKey(w Window) string {
	switch w.Kind {
	case KindExplorer:
		return "explorer|" + w.Title
	case KindPackaged:
		return "packaged|" + w.AppID
	}
	return "exe|" + strings.ToLower(w.Exe)
}

// Plan decides what to do for each saved window, given what is open now.
func Plan(saved, open []Window) []Step {
	isOpen := map[string]bool{}
	for _, w := range open {
		isOpen[appKey(w)] = true
	}
	seen := map[string]bool{}
	var steps []Step
	for _, w := range saved {
		if Excluded(w) {
			continue
		}
		s := decide(w, isOpen[appKey(w)])
		key := appKey(w) + "|" + string(s.Action) + "|" + s.Args
		if seen[key] {
			continue
		}
		seen[key] = true
		steps = append(steps, s)
	}
	return steps
}

func decide(w Window, open bool) Step {
	s := Step{Name: w.Name(), Exe: w.Exe}
	switch {
	case open:
		s.Action = ActionAlreadyOpen
	case w.Elevated:
		s.Action = ActionAdmin
		s.Reason = "was running as administrator; open it yourself"
	case w.Kind == KindExplorer:
		s.Action = ActionNotSupported
		s.Reason = "File Explorer windows come in a later version"
	case w.Kind == KindPackaged:
		s.Action = ActionNotSupported
		s.Reason = "Store apps come in a later version"
	case IsShell(w.Exe):
		// Arguments are dropped: replaying them could run a command again.
		s.Action = ActionLaunch
	case w.Kind == KindConsole:
		s.Action = ActionSkip
		s.Reason = "command-line program; running it again could repeat its work"
	case selfRestoring[ExeName(w.Exe)]:
		// Started once, without old links, so it brings back its own windows.
		s.Action = ActionLaunch
	default:
		s.Action = ActionLaunch
		s.Args = w.Args
	}
	return s
}
