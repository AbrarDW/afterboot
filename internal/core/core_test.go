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
		{Exe: `C:\chrome.exe`, Kind: KindDesktop, Args: "https://old.example"},
		{Exe: `C:\open.exe`, Kind: KindDesktop},
		{Exe: `C:\admin.exe`, Kind: KindDesktop, Elevated: true},
		{Exe: `C:\cmd.exe`, Kind: KindConsole, Args: "/c deploy.bat"},
		{Exe: `C:\python.exe`, Kind: KindConsole, Args: "job.py"},
		{Title: "Downloads", Kind: KindExplorer},
		{Title: "Calculator", Kind: KindPackaged, AppID: "calc!App"},
		{Exe: `C:\Taskmgr.exe`, Kind: KindDesktop},
	}
	open := []Window{{Exe: `c:\OPEN.exe`, Kind: KindDesktop}}
	want := []struct {
		action Action
		name   string
		args   string
	}{
		{ActionLaunch, "vlc", "a.mp4"},
		{ActionLaunch, "vlc", "b.mp4"},
		{ActionLaunch, "chrome", ""},
		{ActionAlreadyOpen, "open", ""},
		{ActionAdmin, "admin", ""},
		{ActionLaunch, "cmd", ""},
		{ActionSkip, "python", ""},
		{ActionNotSupported, "Downloads", ""},
		{ActionNotSupported, "Calculator", ""},
	}
	got := Plan(saved, open)
	if len(got) != len(want) {
		t.Fatalf("got %d steps, want %d: %+v", len(got), len(want), got)
	}
	for i, w := range want {
		if got[i].Action != w.action || got[i].Name != w.name || got[i].Args != w.args {
			t.Errorf("step %d = %+v, want %+v", i, got[i], w)
		}
	}
}
