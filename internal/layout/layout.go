package layout

type Key struct {
	Rune      rune
	ShiftRune rune
	Label     string
	Width     int
	Finger    string
}

type Layout struct {
	Lang string
	Rows [][]Key
}

func Get(lang string) *Layout {
	switch lang {
	case "en":
		return EN()
	default:
		return EN()
	}
}