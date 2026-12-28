package session

type Session struct {
	Target []rune
	Typed  []rune
	Errors map[int]bool

	Cursor int // позиция курсора: 0..len(Typed)

	totalKeystrokes int
	errorKeystrokes int
}

func NewFromLesson(text string) *Session {
	s := &Session{
		Typed:  make([]rune, 0, len(text)),
		Errors: make(map[int]bool),
	}
	s.Reset(text)
	return s
}

func (s *Session) Reset(text string) {
	s.Target = []rune(text)
	s.Typed = s.Typed[:0]
	s.Errors = make(map[int]bool)
	s.Cursor = 0
	s.totalKeystrokes = 0
	s.errorKeystrokes = 0
}

func (s *Session) Append(r rune) {
	pos := s.Cursor
	if pos < 0 {
		pos = 0
	}
	if pos > len(s.Typed) {
		pos = len(s.Typed)
	}

	s.Typed = append(s.Typed, 0)
	copy(s.Typed[pos+1:], s.Typed[pos:])
	s.Typed[pos] = r

	s.shiftErrorsRight(pos)

	s.totalKeystrokes++

	if len(s.Target) > 0 && pos < len(s.Target) {
		if r != s.Target[pos] {
			s.Errors[pos] = true
			s.errorKeystrokes++
		} else {
			delete(s.Errors, pos)
		}
	}

	s.Cursor = pos + 1
}

func (s *Session) Backspace() {
	if s.Cursor == 0 || len(s.Typed) == 0 {
		return
	}
	pos := s.Cursor - 1
	s.deleteAt(pos)
	s.Cursor = pos
}

func (s *Session) Delete() {
	if s.Cursor >= len(s.Typed) {
		return
	}
	s.deleteAt(s.Cursor)
}

func (s *Session) deleteAt(pos int) {
	if pos < 0 || pos >= len(s.Typed) {
		return
	}
	copy(s.Typed[pos:], s.Typed[pos+1:])
	s.Typed = s.Typed[:len(s.Typed)-1]

	delete(s.Errors, pos)
	s.shiftErrorsLeft(pos + 1)
}

func (s *Session) shiftErrorsRight(from int) {
	newErr := make(map[int]bool, len(s.Errors))
	for k, v := range s.Errors {
		if k >= from {
			newErr[k+1] = v
		} else {
			newErr[k] = v
		}
	}
	s.Errors = newErr
}

func (s *Session) shiftErrorsLeft(from int) {
	newErr := make(map[int]bool, len(s.Errors))
	for k, v := range s.Errors {
		if k >= from {
			newErr[k-1] = v
		} else {
			newErr[k] = v
		}
	}
	s.Errors = newErr
}

func (s *Session) MoveLeft() {
	if s.Cursor > 0 {
		s.Cursor--
	}
}

func (s *Session) MoveRight() {
	if s.Cursor < len(s.Typed) {
		s.Cursor++
	}
}

func (s *Session) Home() { s.Cursor = 0 }
func (s *Session) End()  { s.Cursor = len(s.Typed) }

func (s *Session) MoveUp(width int) {
	if width <= 0 {
		return
	}
	line, col := s.lineCol(width)
	if line == 0 {
		s.Cursor = col
		if s.Cursor > len(s.Typed) {
			s.Cursor = len(s.Typed)
		}
		return
	}
	s.Cursor = s.posAt(width, line-1, col)
}

func (s *Session) MoveDown(width int) {
	if width <= 0 {
		return
	}
	line, col := s.lineCol(width)
	totalLines := s.lineCount(width)
	if line >= totalLines-1 {
		s.Cursor = len(s.Typed)
		return
	}
	s.Cursor = s.posAt(width, line+1, col)
}

func (s *Session) lineCol(width int) (int, int) {
	if width <= 0 {
		return 0, 0
	}
	line, col := 0, 0
	for i := 0; i < s.Cursor && i < len(s.Typed); i++ {
		col++
		if col >= width {
			line++
			col = 0
		}
	}
	return line, col
}

func (s *Session) posAt(width, line, col int) int {
	if width <= 0 {
		return 0
	}
	pos := 0
	curLine, curCol := 0, 0
	for pos < len(s.Typed) && curLine < line {
		curCol++
		if curCol >= width {
			curLine++
			curCol = 0
		}
		pos++
	}
	for i := 0; i < col && pos < len(s.Typed); i++ {
		if curCol+1 >= width {
			break
		}
		curCol++
		pos++
	}
	return pos
}

func (s *Session) lineCount(width int) int {
	if width <= 0 {
		return 1
	}
	if len(s.Typed) == 0 {
		return 1
	}
	return (len(s.Typed)-1)/width + 1
}

func (s *Session) IsError(pos int) bool { return s.Errors[pos] }
func (s *Session) CursorPos() int       { return s.Cursor }
func (s *Session) Total() int           { return s.totalKeystrokes }
func (s *Session) ErrorCount() int      { return s.errorKeystrokes }

func (s *Session) Accuracy() float64 {
	if s.totalKeystrokes == 0 {
		return 100
	}
	return 100 * float64(s.totalKeystrokes-s.errorKeystrokes) / float64(s.totalKeystrokes)
}

func (s *Session) Progress() float64 {
	if len(s.Target) == 0 {
		return 0
	}
	p := float64(len(s.Typed)) / float64(len(s.Target))
	if p > 1 {
		p = 1
	}
	return p
}

func (s *Session) Done() bool {
	return len(s.Target) > 0 && len(s.Typed) >= len(s.Target)
}