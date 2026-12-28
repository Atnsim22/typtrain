package render

import (
	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"

	"typing-trainer/internal/session"
)

func DrawTextView(s tcell.Screen, sess *session.Session, vp *Viewport, x, y, w, h int) {
	base := tcell.StyleDefault
	drawBox(s, x, y, w, h, base)

	innerX, innerY := x+1, y+1
	innerW, innerH := w-2, h-2
	if innerW < 1 || innerH < 1 {
		return
	}

	type cell struct {
		r   rune
		pos int
	}
	var lines [][]cell
	var cur []cell
	curW := 0

	cursorLine, cursorCol := 0, 0
	cursorPlaced := false

	for i, r := range sess.Typed {
		rw := runewidth.RuneWidth(r)
		if curW+rw > innerW {
			lines = append(lines, cur)
			cur = nil
			curW = 0
		}
		if i == sess.Cursor && !cursorPlaced {
			cursorLine = len(lines)
			cursorCol = curW
			cursorPlaced = true
		}
		cur = append(cur, cell{r, i})
		curW += rw
	}
	lines = append(lines, cur)

	if !cursorPlaced && sess.Cursor == len(sess.Typed) {
		cursorLine = len(lines) - 1
		w2 := 0
		for _, c := range lines[cursorLine] {
			w2 += runewidth.RuneWidth(c.r)
		}
		cursorCol = w2
	}

	start := 0
	if len(lines) > innerH {
		if cursorLine >= innerH {
			start = cursorLine - innerH + 1
		}
	}

	for i, line := range lines[start:] {
		yy := innerY + i
		if yy >= innerY+innerH {
			break
		}
		xx := innerX
		for _, c := range line {
			style := base
			if sess.IsError(c.pos) {
				style = style.Foreground(tcell.ColorWhite).Background(tcell.ColorDarkRed)
			}
			s.SetContent(xx, yy, c.r, nil, style)
			xx += runewidth.RuneWidth(c.r)
		}
	}

	// курсор
	if cursorLine >= start && cursorLine < start+innerH {
		yy := innerY + (cursorLine - start)
		xx := innerX + cursorCol
		if xx < innerX+innerW {
			if sess.Cursor < len(sess.Typed) {
				r := sess.Typed[sess.Cursor]
				s.SetContent(xx, yy, r, nil, base.Reverse(true))
			} else {
				s.SetContent(xx, yy, ' ', nil, base.Reverse(true))
			}
		}
	}

	// подсказка на верхней рамке
	if len(sess.Target) > 0 && sess.Cursor < len(sess.Target) {
		next := sess.Target[sess.Cursor]
		hint := " next: " + string(next) + " "
		drawString(s, innerX, y, innerW, hint, base.Foreground(tcell.ColorYellow))
	}
}

func drawBox(s tcell.Screen, x, y, w, h int, style tcell.Style) {
	if w < 2 || h < 2 {
		return
	}
	for xx := x + 1; xx < x+w-1; xx++ {
		s.SetContent(xx, y, '─', nil, style)
		s.SetContent(xx, y+h-1, '─', nil, style)
	}
	for yy := y + 1; yy < y+h-1; yy++ {
		s.SetContent(x, yy, '│', nil, style)
		s.SetContent(x+w-1, yy, '│', nil, style)
	}
	s.SetContent(x, y, '┌', nil, style)
	s.SetContent(x+w-1, y, '┐', nil, style)
	s.SetContent(x, y+h-1, '└', nil, style)
	s.SetContent(x+w-1, y+h-1, '┘', nil, style)
}

func drawString(s tcell.Screen, x, y, maxW int, str string, style tcell.Style) {
	xx := x
	for _, r := range str {
		rw := runewidth.RuneWidth(r)
		if xx+rw > x+maxW {
			break
		}
		s.SetContent(xx, y, r, nil, style)
		xx += rw
	}
}