package main

import (
	"testing"

	"github.com/crgimenes/filo-term-go/screen"
)

func TestClick(t *testing.T) {
	c := screen.New(60, 12)
	l := &tableList{all: []TableInfo{{Name: "orders"}, {Name: "items"}, {Name: "users"}}}
	l.shown = l.all
	a := &app{views: []view{l}}
	l.draw(a, c, viewTop, viewLeft, 8, 56)
	a.mouse(screen.Mouse{X: viewLeft + 3, Y: viewTop + 3, Action: screen.MousePress}) // header, rule, orders, items
	if l.table.Cursor != 1 {
		t.Fatalf("click on the second table: cursor %d", l.table.Cursor)
	}
	a.mouse(screen.Mouse{X: viewLeft + 3, Y: viewTop + 1, Action: screen.MousePress})
	if l.table.Cursor != 1 {
		t.Fatalf("click on the rule moved the cursor to %d", l.table.Cursor)
	}

	d := &tableData{query: true, header: []string{"id", "name"}}
	for _, r := range [][]any{{int64(1), "ana"}, {int64(2), "bruno"}, {int64(3), "carla"}} {
		d.add(r)
	}
	d.measure()
	d.draw(a, c, viewTop, viewLeft, 8, 56)
	x := d.widths[0] + colGap + 1 // inside the second column
	d.click(a, 4, x, false)
	if d.row != 2 || d.col != 1 {
		t.Fatalf("click on carla's name: row %d col %d", d.row, d.col)
	}
	d.click(a, 3, d.widths[0], false) // the gap between the columns
	if d.row != 2 || d.col != 1 {
		t.Fatalf("a click between columns moved the cursor to %d,%d", d.row, d.col)
	}
}
