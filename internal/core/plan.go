package core

import "strings"

type Action string

const (
	ActionLaunch      Action = "launch"
	ActionAlreadyOpen Action = "already open"
	ActionAdmin       Action = "needs administrator"
	ActionSkip        Action = "skipped"
)

type Step struct {
	Action Action
	Window Window
	Args   string // what to launch with, which may be less than was recorded
	Reason string
}

// Key identifies what a window belongs to: a program, a Store app or a folder.
func Key(w Window) string {
	switch {
	case w.Kind == KindExplorer && len(w.Folders) > 0:
		return "folder|" + strings.ToLower(w.Folders[0].Path)
	case w.Kind == KindExplorer:
		return "explorer|" + w.TitleID
	case w.Kind == KindPackaged:
		return "packaged|" + strings.ToLower(w.AppID)
	}
	return "exe|" + strings.ToLower(w.Exe)
}

// Expand splits File Explorer windows so that each tab stands on its own. Windows
// has no supported way to reopen tabs, so each comes back as a separate window,
// stepped a little so they don't hide each other.
func Expand(windows []Window) []Window {
	var out []Window
	for _, w := range windows {
		if len(w.Folders) < 2 {
			out = append(out, w)
			continue
		}
		for i, f := range w.Folders {
			tab := w
			tab.Folders = []Folder{f}
			if i > 0 && w.Placement != nil && w.Placement.State == StateNormal {
				p, step := *w.Placement, int32(i)*30
				p.Rect = Rect{p.Rect.Left + step, p.Rect.Top + step, p.Rect.Right + step, p.Rect.Bottom + step}
				tab.Placement = &p
			}
			out = append(out, tab)
		}
	}
	return out
}

// Plan decides what to do for each saved window, given what is open now.
func Plan(saved, open []Window) []Step {
	isOpen := map[string]bool{}
	for _, w := range Expand(open) {
		isOpen[Key(w)] = true
	}
	seen := map[string]bool{}
	var steps []Step
	for _, w := range Expand(saved) {
		if Excluded(w) {
			continue
		}
		s := decide(w, isOpen[Key(w)])
		key := Key(w) + "|" + string(s.Action) + "|" + s.Args
		if seen[key] {
			continue
		}
		seen[key] = true
		steps = append(steps, s)
	}
	return steps
}

func decide(w Window, open bool) Step {
	s := Step{Window: w}
	switch {
	case open:
		s.Action = ActionAlreadyOpen
	case w.Elevated:
		s.Action = ActionAdmin
		s.Reason = "was running as administrator; open it yourself"
	case w.Kind == KindExplorer && len(w.Folders) == 0:
		s.Action = ActionSkip
		s.Reason = "its folder couldn't be read when it was saved"
	case w.Kind == KindExplorer, w.Kind == KindPackaged:
		s.Action = ActionLaunch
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
