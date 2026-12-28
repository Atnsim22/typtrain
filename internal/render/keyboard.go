package render

import (
	"github.com/gdamore/tcell/v2"

	"typing-trainer/internal/layout"
)

func DrawKeyboard(s tcell.Screen, l *layout.Layout, vp *Viewport, x, y, w, h int, lastRune rune, hasKey bool) {
	base := tcell.StyleDefault
	hi := base.Foreground(tcell.ColorBlack).Background(tcell.ColorYellow)

	cellW := vp.KeyCellW
	cellH := vp.KeyCellH
	if cellH < 1 {
		cellH = 1
	}

	rowY := y
	for _, row := range l.Rows {
		rowW := 0
		for _, k := range row {
			rowW += keyWidth(k, cellW) + 1
		}
		rowW--

		startX := x + (w-rowW)/2
		if startX < x {
			startX = x
		}
		xx := startX
		for _, k := range row {
			kw := keyWidth(k, cellW)
			style := base
			if hasKey && (k.Rune == lastRune || k.ShiftRune == lastRune) {
				style = hi
			}
			drawKey(s, xx, rowY, kw, cellH, k, style)
			xx += kw + 1
		}
		rowY += cellH
		if cellH > 1 {
			rowY++
		}
	}
}

func keyWidth(k layout.Key, cellW int) int {
	w := k.Width*cellW + 2
	if w < 5 {
		w = 5
	}
	return w
}

func drawKey(s tcell.Screen, x, y, w, h int, k layout.Key, style tcell.Style) {
	if w < 5 {
		w = 5
	}
	if h < 1 {
		h = 1
	}

	for xx := x + 1; xx < x+w-1; xx++ {
		s.SetContent(xx, y, '─', nil, style)
	}
	s.SetContent(x, y, '┌', nil, style)
	s.SetContent(x+w-1, y, '┐', nil, style)

	for yy := y + 1; yy < y+h-1; yy++ {
		s.SetContent(x, yy, '│', nil, style)
		s.SetContent(x+w-1, yy, '│', nil, style)
	}

	if h > 1 {
		for xx := x + 1; xx < x+w-1; xx++ {
			s.SetContent(xx, y+h-1, '─', nil, style)
		}
		s.SetContent(x, y+h-1, '└', nil, style)
		s.SetContent(x+w-1, y+h-1, '┘', nil, style)
	}

	label := k.Label
	if label == "" {
		label = string(k.Rune)
	}
	lr := []rune(label)
	innerW := w - 2
	lx := x + 1 + (innerW-len(lr))/2
	if lx < x+1 {
		lx = x + 1
	}
	ly := y + (h-1)/2
	xx := lx
	for _, r := range lr {
		if xx >= x+w-1 {
			break
		}
		s.SetContent(xx, ly, r, nil, style)
		xx++
	}
}