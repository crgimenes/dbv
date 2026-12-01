package main

import (
	"time"

	"github.com/crgimenes/filo-term-go/screen"
)

// clicker is a view that knows what a click hits, r rows and x columns into
// the area it draws in; double is the second click on the same cell soon
// after, which opens what the first one picked, as Enter does.
type clicker interface {
	click(a *app, r, x int, double bool)
}

const doubleTime = 400 * time.Millisecond

// mouse: the wheel is the arrows of the screen in front (sideways moves
// across the grid's columns); a click goes to the screen that knows its
// rows. A forms' arrows walk its fields and help closes on any key, so the
// wheel leaves those alone; with the command line open the mouse does
// nothing.
func (a *app) mouse(m screen.Mouse) {
	if len(a.views) == 0 || a.asking() {
		return
	}
	switch a.top().(type) {
	case *helpView, *connForm, *paramForm:
		return
	}
	keys := map[screen.MouseAction]screen.Key{
		screen.MouseWheelUp:    screen.KeyUp,
		screen.MouseWheelDown:  screen.KeyDown,
		screen.MouseWheelLeft:  screen.KeyLeft,
		screen.MouseWheelRight: screen.KeyRight,
	}
	k, ok := keys[m.Action]
	if ok {
		a.handle(k)
		return
	}
	c, ok := a.top().(clicker)
	if m.Action != screen.MousePress || m.Button != 0 || !ok {
		return
	}
	now := time.Now()
	at := [2]int{m.X, m.Y}
	double := at == a.lastClick && now.Sub(a.lastClickAt) < doubleTime
	a.lastClick, a.lastClickAt = at, now
	if double {
		a.lastClickAt = time.Time{}
	}
	a.note = ""
	c.click(a, m.Y-viewTop, m.X-viewLeft, double)
}

func (m *dbMenu) click(a *app, r, _ int, double bool) {
	i := r - 1 // the menu starts a row into the area
	if i < 0 || i >= len(m.configs) {
		return
	}
	m.menu.At = i
	if double {
		m.key(a, screen.KeyEnter)
	}
}

func (l *tableList) click(a *app, r, _ int, double bool) {
	i := l.table.At(r)
	if i < 0 {
		return
	}
	l.table.Cursor = i
	if double {
		l.key(a, screen.KeyEnter)
	}
}

// click on the grid picks the cell, walking the columns as draw lays them.
func (d *tableData) click(a *app, r, x int, double bool) {
	i := d.first + r - 2 // under the header and its rule
	if len(d.header) == 0 || r < 2 || i >= len(d.rows) {
		return
	}
	at := 0
	for j := d.off; j < len(d.header); j++ {
		if !d.shown(j) {
			continue
		}
		if x < at {
			return // the gap between two columns
		}
		if x < at+d.widths[j] {
			d.row, d.col = i, j
			if double {
				d.key(a, screen.KeyEnter)
			}
			return
		}
		at += d.widths[j] + colGap
	}
}
