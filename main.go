package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/gdamore/tcell/v2"

	"typing-trainer/internal/content"
	"typing-trainer/internal/layout"
	"typing-trainer/internal/render"
	"typing-trainer/internal/session"
	"typing-trainer/internal/sound"
)

func main() {
	noSound := flag.Bool("no-sound", false, "disable sound")
	forceAplay := flag.Bool("aplay", false, "use external aplay instead of oto")
	lessonID := flag.String("lesson", "", "lesson id (default: first)")
	flag.Parse()

	// --- Проверка звука через aplay ---
	soundDir := "assets/sounds/en"
	if !*noSound {
		if err := sound.CheckAplay(soundDir); err != nil {
			fmt.Fprintln(os.Stderr, "WARNING: sound check failed:", err)
			fmt.Fprintln(os.Stderr, "Hint: run with --no-sound or fix audio (WirePlumber/PulseAudio)")
		} else {
			fmt.Fprintln(os.Stderr, "sound check: ok (aplay works)")
		}
	}

	lessons, err := content.LoadLessons("en")
	if err != nil {
		fmt.Fprintln(os.Stderr, "load lessons:", err)
		os.Exit(1)
	}
	if len(lessons.Lessons) == 0 {
		fmt.Fprintln(os.Stderr, "no lessons")
		os.Exit(1)
	}

	lesson := lessons.Lessons[0]
	if *lessonID != "" {
		found := false
		for _, l := range lessons.Lessons {
			if l.ID == *lessonID {
				lesson = l
				found = true
				break
			}
		}
		if !found {
			fmt.Fprintf(os.Stderr, "lesson %q not found\n", *lessonID)
			os.Exit(1)
		}
	}

	// --- Инициализация звука ---
	var player sound.Player
	if !*noSound {
		if *forceAplay {
			p, err := sound.NewAplayPlayer(soundDir)
			if err != nil {
				fmt.Fprintln(os.Stderr, "aplay player disabled:", err)
			} else {
				player = p
				defer player.Close()
			}
		} else {
			p, err := sound.NewPlayer(soundDir)
			if err != nil {
				fmt.Fprintln(os.Stderr, "beep player disabled:", err)
				// fallback на aplay
				if pa, err2 := sound.NewAplayPlayer(soundDir); err2 == nil {
					fmt.Fprintln(os.Stderr, "fallback to aplay player")
					player = pa
					defer player.Close()
				}
			} else {
				player = p
				defer player.Close()
			}
		}
	}

	screen, err := tcell.NewScreen()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := screen.Init(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer screen.Fini()

	l := layout.Get("en")
	sess := session.NewFromLesson(lesson.Text)
	vp := render.NewViewport(80, 24, 1.0)

	app := &App{
		screen: screen,
		layout: l,
		sess:   sess,
		vp:     vp,
		player: player,
		lesson: lesson,
	}
	app.Run()
}

type App struct {
	screen tcell.Screen
	layout *layout.Layout
	sess   *session.Session
	vp     *render.Viewport
	player sound.Player
	lesson content.Lesson

	lastKey rune
	hasKey  bool
}

func (a *App) Run() {
	w, h := a.screen.Size()
	a.vp.Recalc(w, h, a.vp.Scale)

	for {
		a.draw()
		ev := a.screen.PollEvent()
		switch ev := ev.(type) {
		case *tcell.EventResize:
			w, h := a.screen.Size()
			a.vp.Recalc(w, h, a.vp.Scale)
			a.screen.Sync()
		case *tcell.EventKey:
			if !a.handleKey(ev) {
				return
			}
		}
	}
}

func (a *App) handleKey(ev *tcell.EventKey) bool {
	// Ctrl-комбинации
	if ev.Modifiers()&tcell.ModCtrl != 0 {
		switch ev.Rune() {
		case '+', '=':
			a.vp.SetScale(a.vp.Scale + 0.1)
			w, h := a.screen.Size()
			a.vp.Recalc(w, h, a.vp.Scale)
			return true
		case '-', '_':
			a.vp.SetScale(a.vp.Scale - 0.1)
			w, h := a.screen.Size()
			a.vp.Recalc(w, h, a.vp.Scale)
			return true
		case '0':
			a.vp.SetScale(1.0)
			w, h := a.screen.Size()
			a.vp.Recalc(w, h, a.vp.Scale)
			return true
		case 'R', 'r':
			a.sess.Reset(a.lesson.Text)
			a.hasKey = false
			return true
		}
	}

	w, _ := a.screen.Size()
	textW := w - 2
	if textW < 1 {
		textW = 1
	}

	switch ev.Key() {
	case tcell.KeyEscape, tcell.KeyCtrlC:
		return false

	case tcell.KeyLeft:
		a.sess.MoveLeft()
		return true
	case tcell.KeyRight:
		a.sess.MoveRight()
		return true
	case tcell.KeyUp:
		a.sess.MoveUp(textW)
		return true
	case tcell.KeyDown:
		a.sess.MoveDown(textW)
		return true
	case tcell.KeyHome:
		a.sess.Home()
		return true
	case tcell.KeyEnd:
		a.sess.End()
		return true

	case tcell.KeyBackspace, tcell.KeyBackspace2:
		a.sess.Backspace()
		a.hasKey = false
		return true
	case tcell.KeyDelete:
		a.sess.Delete()
		return true
	}

	r := ev.Rune()
	if r == 0 {
		return true
	}

	a.sess.Append(r)
	a.lastKey = r
	a.hasKey = true
	if a.player != nil {
		a.player.Play(r)
	}
	return true
}

func (a *App) draw() {
	a.screen.Clear()
	w, h := a.screen.Size()

	statusH := 1
	kbH := a.vp.KeyboardH
	textH := h - kbH - statusH - 1
	if textH < 1 {
		textH = 1
	}

	render.DrawTextView(a.screen, a.sess, a.vp, 0, 0, w, textH)
	render.DrawKeyboard(a.screen, a.layout, a.vp, 0, textH+1, w, kbH, a.lastKey, a.hasKey)
	render.DrawStatus(a.screen, a.sess, a.vp, 0, h-1, w, "en")

	a.screen.Show()
}