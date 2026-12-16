package core

import "testing"

func TestArgsOf(t *testing.T) {
	for _, c := range []struct{ cmd, exe, want string }{
		{`"C:\Program Files\A\a.exe" --x "b c"`, `C:\Program Files\A\a.exe`, `--x "b c"`},
		{`C:\Program Files\A\a.exe file.txt`, `C:\Program Files\A\a.exe`, `file.txt`},
		{`a.exe  one two`, `C:\a.exe`, `one two`},
		{`"C:\a.exe"`, `C:\a.exe`, ``},
		{`a.exe`, `C:\a.exe`, ``},
		{``, `C:\a.exe`, ``},
	} {
		if got := ArgsOf(c.cmd, c.exe); got != c.want {
			t.Errorf("ArgsOf(%q) = %q, want %q", c.cmd, got, c.want)
		}
	}
}

func TestExcluded(t *testing.T) {
	for exe, want := range map[string]bool{
		`C:\Windows\System32\Taskmgr.exe`: true,
		`C:\x\afterboot.exe`:              true,
		`C:\x\VLC-Setup.exe`:              true,
		`C:\x\unins000.exe`:               true,
		`C:\x\notepad++.exe`:              false,
		`C:\x\chrome.exe`:                 false,
	} {
		if got := Excluded(Window{Exe: exe}); got != want {
			t.Errorf("Excluded(%s) = %v", exe, got)
		}
	}
}

func TestPlan(t *testing.T) {
	saved := []Window{
		{Exe: `C:\vlc.exe`, Kind: KindDesktop, Args: "a.mp4"},
		{Exe: `C:\vlc.exe`, Kind: KindDesktop, Args: "a.mp4"}, // second window, same command
		{Exe: `C:\vlc.exe`, Kind: KindDesktop, Args: "b.mp4"},
		{Exe: `C:\chrome.exe`, Kind: KindDesktop, Args: `--profile-directory="Profile 2" https://old.example`},
		{Exe: `C:\open.exe`, Kind: KindDesktop},
		{Exe: `C:\admin.exe`, Kind: KindDesktop, Elevated: true},
		{Exe: `C:\cmd.exe`, Kind: KindConsole, Args: "/c deploy.bat"},
		{Exe: `C:\python.exe`, Kind: KindConsole, Args: "job.py"},
		{Kind: KindExplorer, Folders: []Folder{{`C:\Down`, "Down"}, {`D:\Open`, "Open"}}},
		{Kind: KindExplorer},
		{Kind: KindPackaged, AppID: "Microsoft.WindowsCalculator_8wekyb3d8bbwe!App"},
		{Exe: `C:\Taskmgr.exe`, Kind: KindDesktop},
	}
	open := []Window{
		{Exe: `c:\OPEN.exe`, Kind: KindDesktop},
		{Kind: KindExplorer, Folders: []Folder{{`C:\Other`, "Other"}, {`d:\open`, "Open"}}},
	}
	want := []struct {
		action Action
		name   string
		args   string
	}{
		{ActionLaunch, "vlc", "a.mp4"},
		{ActionLaunch, "vlc", "b.mp4"},
		{ActionLaunch, "chrome", `--profile-directory="Profile 2"`},
		{ActionAlreadyOpen, "open", ""},
		{ActionAdmin, "admin", ""},
		{ActionLaunch, "cmd", ""},
		{ActionSkip, "python", ""},
		{ActionLaunch, "Down", ""},
		{ActionAlreadyOpen, "Open", ""},
		{ActionSkip, "File Explorer", ""},
		{ActionLaunch, "Calculator", ""},
	}
	got := Plan(saved, open, nil)
	if len(got) != len(want) {
		t.Fatalf("got %d steps, want %d: %+v", len(got), len(want), got)
	}
	for i, w := range want {
		if got[i].Action != w.action || got[i].Window.Name() != w.name || got[i].Args != w.args {
			t.Errorf("step %d = %+v, want %+v", i, got[i], w)
		}
	}
}

func TestStoreAppName(t *testing.T) {
	for id, want := range map[string]string{
		"Microsoft.Paint_8wekyb3d8bbwe!App":                                                   "Paint",
		"windows.immersivecontrolpanel_cw5n1h2txyewy!microsoft.windows.immersivecontrolpanel": "Settings",
		"Claude_pzs8sxrjxfjjc!Claude":                                                         "Claude",
		"Vendor.Windows_x!App":                                                                "Windows",
	} {
		if got := storeAppName(id); got != want {
			t.Errorf("%s: got %s", id, got)
		}
	}
}

func TestRules(t *testing.T) {
	saved := []Window{
		{Exe: `C:\a.exe`, Kind: KindDesktop},
		{Exe: `C:\b.exe`, Kind: KindDesktop},
		{Exe: `C:\python.exe`, Kind: KindConsole, Args: "server.py"},
		{Kind: KindPackaged, AppID: "Microsoft.Paint_8wekyb3d8bbwe!App"},
		{Exe: `C:\typo.exe`, Kind: KindDesktop},
	}
	got := Plan(saved, nil, Rules{"a.exe": RuleNever, "b.exe": RuleReposition, "python.exe": RuleLaunch, "microsoft.paint": RuleNever, "typo.exe": "nevr"})
	want := []Action{ActionLeave, ActionLaunch, ActionLaunch}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i, a := range want {
		if got[i].Action != a {
			t.Errorf("step %d: got %s, want %s", i, got[i].Action, a)
		}
	}
	if got[1].Args != "server.py" {
		t.Errorf("an explicit launch rule should keep arguments, got %q", got[1].Args)
	}
}

func TestSavedCounts(t *testing.T) {
	got := SavedCounts([]Window{
		{Exe: `C:\a.exe`, Kind: KindDesktop, Class: "Main"},
		{Exe: `C:\A.exe`, Kind: KindDesktop, Class: "Main"},
		{Exe: `C:\a.exe`, Kind: KindDesktop, Class: "Toolbox"},
		{Exe: `C:\chrome.exe`, Kind: KindDesktop, Class: "Chrome"},
		{Exe: `C:\chrome.exe`, Kind: KindDesktop, Class: "Chrome"},
	})
	if len(got) != 1 || got[`exe|c:\a.exe`] != 2 {
		t.Errorf("got %v", got)
	}
}
