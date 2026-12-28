package sound

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/speaker"
	"github.com/gopxl/beep/v2/wav"
)

type Player interface {
	Play(r rune) error
	Close() error
}

// ---------- beep/oto backend ----------

type beepPlayer struct {
	mu      sync.Mutex
	buffers map[rune]*beep.Buffer
}

func newBeepPlayer(dir string) (Player, error) {
	p := &beepPlayer{buffers: make(map[rune]*beep.Buffer)}

	var runes []rune
	for r := 'a'; r <= 'z'; r++ {
		runes = append(runes, r)
	}
	for r := '0'; r <= '9'; r++ {
		runes = append(runes, r)
	}
	runes = append(runes, ' ', '.', ',', ';', '\'', '-', '=', '[', ']', '\\', '/')

	var format beep.Format
	loaded := 0
	for _, r := range runes {
		path := filepath.Join(dir, fileName(r))
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		streamer, fmt2, err := wav.Decode(f)
		f.Close()
		if err != nil {
			continue
		}
		if loaded == 0 {
			format = fmt2
		}
		buf := beep.NewBuffer(fmt2)
		buf.Append(streamer)
		streamer.Close()
		p.buffers[r] = buf
		loaded++
	}
	if loaded == 0 {
		return nil, fmt.Errorf("no sounds loaded from %s", dir)
	}

	speaker.Init(format.SampleRate, format.SampleRate.N(1_000_000_000/60))
	return p, nil
}

func (p *beepPlayer) Play(r rune) error {
	if r >= 'A' && r <= 'Z' {
		r = r + ('a' - 'A')
	}
	p.mu.Lock()
	buf, ok := p.buffers[r]
	p.mu.Unlock()
	if !ok {
		return nil
	}
	streamer := buf.Streamer(0, buf.Len())
	speaker.Play(streamer)
	return nil
}

func (p *beepPlayer) Close() error {
	speaker.Clear()
	return nil
}

// ---------- aplay backend (fallback) ----------

type aplayPlayer struct {
	dir string
	mu  sync.Mutex
}

func newAplayPlayer(dir string) (Player, error) {
	if _, err := exec.LookPath("aplay"); err != nil {
		return nil, fmt.Errorf("aplay not found: %w", err)
	}
	return &aplayPlayer{dir: dir}, nil
}

func (p *aplayPlayer) Play(r rune) error {
	if r >= 'A' && r <= 'Z' {
		r = r + ('a' - 'A')
	}
	path := filepath.Join(p.dir, fileName(r))
	if _, err := os.Stat(path); err != nil {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	cmd := exec.Command("aplay", "-q", path)
	return cmd.Run()
}

func (p *aplayPlayer) Close() error { return nil }

// ---------- Общий конструктор ----------

// NewPlayer создаёт beep-плеер. Если он не инициализируется — возвращает ошибку.
func NewPlayer(dir string) (Player, error) {
	return newBeepPlayer(dir)
}

// NewAplayPlayer создаёт fallback-плеер через внешний aplay.
func NewAplayPlayer(dir string) (Player, error) {
	return newAplayPlayer(dir)
}

// ---------- Проверка звука через aplay ----------

// CheckAplay проверяет, что aplay может воспроизвести тестовый WAV.
// Возвращает nil, если звук есть; ошибку — если нет.
func CheckAplay(dir string) error {
	test := filepath.Join(dir, "a.wav")
	if _, err := os.Stat(test); err != nil {
		return fmt.Errorf("test wav not found: %s", test)
	}
	if _, err := exec.LookPath("aplay"); err != nil {
		return fmt.Errorf("aplay not found in PATH")
	}
	cmd := exec.Command("aplay", "-q", test)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("aplay failed: %w: %s", err, string(out))
	}
	return nil
}

// ---------- fileName ----------

func fileName(r rune) string {
	switch r {
	case ' ':
		return "space.wav"
	case '.':
		return "dot.wav"
	case ',':
		return "comma.wav"
	case ';':
		return "semicolon.wav"
	case '\'':
		return "quote.wav"
	case '-':
		return "minus.wav"
	case '=':
		return "equals.wav"
	case '[':
		return "lbracket.wav"
	case ']':
		return "rbracket.wav"
	case '\\':
		return "backslash.wav"
	case '/':
		return "slash.wav"
	}
	return string(r) + ".wav"
}

// ---------- Вспомогательное: пауза для aplay (опционально) ----------

func sleepMs(ms int) {
	time.Sleep(time.Duration(ms) * time.Millisecond)
}