package dialog

import "syscall"

const (
	firstAction     = 200
	closeButton     = 8 // IDCLOSE
	tdcbfClose      = 0x20
	tdfCommandLinks = 0x10
	tdfSizeToText   = 0x01000000

	tdnButtonClicked = 2
	tdmEnableButton  = 0x400 + 111
)

var (
	runAction     func(i int) bool // guarded by mu
	actionCount   int
	onReportEvent = syscall.NewCallback(func(hwnd, event, wp, lp, data uintptr) uintptr {
		i := int(wp) - firstAction
		if event != tdnButtonClicked || i < 0 || i >= actionCount {
			return 0
		}
		if runAction(i) {
			pSend.Call(hwnd, tdmEnableButton, wp, 0)
		}
		return 1 // keep the window open for the other apps
	})
)

// Report shows what happened, with a button for each action. run returns true
// once an action is done, which disables its button.
func Report(text string, actions []string, run func(i int) bool) error {
	mu.Lock()
	defer mu.Unlock()
	runAction, actionCount = run, len(actions)
	o := options{
		heading: "Restore report", text: text,
		flags: tdfAllowCancel | tdfSizeToText, common: tdcbfClose,
		initial: closeButton, onEvent: onReportEvent,
	}
	for i, label := range actions {
		o.buttons = append(o.buttons, button{uint32(firstAction + i), label})
	}
	if len(actions) > 0 {
		o.flags |= tdfCommandLinks
	}
	_, err := show(o)
	return err
}
