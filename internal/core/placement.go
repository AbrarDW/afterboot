package core

// Rect is in physical screen pixels.
type Rect struct {
	Left   int32 `json:"left"`
	Top    int32 `json:"top"`
	Right  int32 `json:"right"`
	Bottom int32 `json:"bottom"`
}

func (r Rect) width() int32  { return r.Right - r.Left }
func (r Rect) height() int32 { return r.Bottom - r.Top }

func (r Rect) contains(x, y int32) bool {
	return x >= r.Left && x < r.Right && y >= r.Top && y < r.Bottom
}

func (r Rect) centre() (x, y int32) { return r.Left + r.width()/2, r.Top + r.height()/2 }

type WindowState string

const (
	StateNormal    WindowState = "normal"
	StateMinimized WindowState = "minimized"
	StateMaximized WindowState = "maximized"
)

// Placement is where a window was.
type Placement struct {
	State WindowState `json:"state"`
	// Rect is where the window is when neither minimized nor maximized.
	Rect Rect `json:"rect"`
	// RestoreMaximized means a minimized window returns to maximized when clicked.
	RestoreMaximized bool `json:"restoreMaximized,omitempty"`
	// MonitorID names the physical screen. MonitorWork is its area without the taskbar.
	MonitorID   string `json:"monitorId"`
	MonitorWork Rect   `json:"monitorWork"`
}

type Monitor struct {
	ID      string
	Work    Rect
	Primary bool
}

// Fit moves a saved placement onto the monitors connected now. If nothing
// changed, the placement is returned exactly as it was saved.
func Fit(p Placement, monitors []Monitor) Placement {
	m, ok := pickMonitor(p, monitors)
	if !ok {
		return p
	}
	from, to := p.MonitorWork, m.Work
	if from != to {
		p.Rect = clamp(Rect{
			p.Rect.Left - from.Left + to.Left, p.Rect.Top - from.Top + to.Top,
			p.Rect.Right - from.Left + to.Left, p.Rect.Bottom - from.Top + to.Top,
		}, to)
	}
	// A window is maximized on whichever screen its normal position is on, and
	// the two can differ if it was dragged across while maximized.
	if p.State == StateMaximized || p.RestoreMaximized {
		if x, y := p.Rect.centre(); !to.contains(x, y) {
			p.Rect = clamp(p.Rect, to)
		}
	}
	p.MonitorID, p.MonitorWork = m.ID, m.Work
	return p
}

func pickMonitor(p Placement, monitors []Monitor) (Monitor, bool) {
	for _, m := range monitors {
		if p.MonitorID != "" && m.ID == p.MonitorID {
			return m, true
		}
	}
	// The same screen can get a new ID when plugged in elsewhere.
	for _, m := range monitors {
		if m.Work == p.MonitorWork {
			return m, true
		}
	}
	for _, m := range monitors {
		if m.Primary {
			return m, true
		}
	}
	return Monitor{}, false
}

// clamp shrinks and moves r so that it lies inside area.
func clamp(r, area Rect) Rect {
	w, h := min(r.width(), area.width()), min(r.height(), area.height())
	left := max(area.Left, min(r.Left, area.Right-w))
	top := max(area.Top, min(r.Top, area.Bottom-h))
	return Rect{left, top, left + w, top + h}
}
