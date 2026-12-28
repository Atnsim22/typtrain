package render

import (
	"fmt"

	"github.com/gdamore/tcell/v2"

	"typing-trainer/internal/session"
)

func DrawStatus(s tcell.Screen, sess *session.Session, vp *Viewport, x, y, w int, lang string) {
	style := tcell.StyleDefault.Foreground(tcell.ColorBlack).Background(tcell.ColorWhite)
	for xx := x; xx < x+w; xx++ {
		s.SetContent(xx, y, ' ', nil, style)
	}
	text := fmt.Sprintf(" %s | WPM: %.0f | Acc: %.0f%% | Progress: %.0f%% | Scale: %.1fx | Ctrl+/- zoom, Ctrl+R reset, Esc quit",
		lang, wpm(sess), sess.Accuracy(), sess.Progress()*100, vp.Scale)
	xx := x
	for _, r := range text {
		if xx >= x+w {
			break
		}
		s.SetContent(xx, y, r, nil, style)
		xx++
	}
}

func wpm(s *session.Session) float64 {
	return float64(len(s.Typed)) / 5.0
}