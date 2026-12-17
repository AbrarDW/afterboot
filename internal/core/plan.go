package core

import "strings"

type Action string

const (
	ActionLaunch      Action = "launch"
	ActionAlreadyOpen Action = "already open"
	ActionAdmin       Action = "needs administrator"
	ActionSkip        Action = "skipped"
	ActionLeave       Action = "left to open by itself"
	ActionNever       Action = "never restored"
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
func Plan(saved, open []Window, rules Rules) []Step {
	isOpen := map[string]bool{}
	for _, w := range Expand(open) {
		isOpen[Key(w)] = true
	}
	seen := map[string]bool{}
	var steps []Step
	for _, w := range Expand(saved) {
		rule := rules.For(w)
		if Excluded(w) || rule == RuleNever {
			continue
		}
		s := decide(w, isOpen[Key(w)], rule)
		key := Key(w) + "|" + string(s.Action) + "|" + s.Args
		if seen[key] {
			continue
		}
		seen[key] = true
		steps = append(steps, s)
	}
	return steps
}

// Preview says what a restore would do with each saved window if nothing were
// open, without hiding any.
func Preview(saved []Window, rules Rules) []Step {
	var steps []Step
	for _, w := range Expand(saved) {
		if rule := rules.For(w); rule == RuleNever {
			steps = append(steps, Step{Action: ActionNever, Window: w})
		} else {
			steps = append(steps, decide(w, false, rule))
		}
	}
	return steps
}

func decide(w Window, open bool, rule Rule) Step {
	s := Step{Window: w, Args: launchArgs(w, rule)}
	switch {
	case open:
		s.Action = ActionAlreadyOpen
	case rule == RuleReposition:
		s.Action = ActionLeave
	case w.Elevated:
		s.Action = ActionAdmin
		s.Reason = "it was running as administrator"
	case w.Kind == KindExplorer && len(w.Folders) == 0:
		s.Action = ActionSkip
		s.Reason = "its folder couldn't be read when it was saved"
	case w.Kind == KindConsole && !IsShell(w.Exe) && rule != RuleLaunch:
		s.Action, s.Args = ActionSkip, ""
		s.Reason = "command-line program; running it again could repeat its work"
	default:
		s.Action = ActionLaunch
	}
	return s
}

func launchArgs(w Window, rule Rule) string {
	switch {
	case rule == RuleLaunch:
		return w.Args
	case IsShell(w.Exe):
		return "" // replaying arguments could run a command again
	case selfRestoring[ExeName(w.Exe)]:
		return browserProfileArgs(w.Args)
	}
	return w.Args
}

// SavedCounts says how many windows each app had. Only windows of the same type
// are counted together, so a main window and its toolbox don't look like two copies.
// Apps that bring back their own windows are left out.
func SavedCounts(saved []Window) map[string]int {
	byType, out := map[string]int{}, map[string]int{}
	for _, w := range saved {
		if selfRestoring[ExeName(w.Exe)] && w.Kind == KindDesktop {
			continue
		}
		byType[Key(w)+"|"+w.Class]++
		out[Key(w)] = max(out[Key(w)], byType[Key(w)+"|"+w.Class])
	}
	return out
}
