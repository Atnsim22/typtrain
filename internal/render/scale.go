package render

type Viewport struct {
	Width, Height int
	Scale         float64
	KeyCellW      int
	KeyCellH      int
	KeyboardH     int
	TextRows      int
}

func NewViewport(w, h int, scale float64) *Viewport {
	vp := &Viewport{}
	vp.Recalc(w, h, scale)
	return vp
}

func (v *Viewport) SetScale(s float64) {
	if s < 0.5 {
		s = 0.5
	}
	if s > 2.0 {
		s = 2.0
	}
	v.Scale = s
}

func (v *Viewport) Recalc(w, h int, scale float64) {
	if scale < 0.5 {
		scale = 0.5
	}
	if scale > 2.0 {
		scale = 2.0
	}
	v.Width, v.Height, v.Scale = w, h, scale

	v.KeyCellW = int(3 * scale)
	if v.KeyCellW < 3 {
		v.KeyCellW = 3
	}
	v.KeyCellH = 1
	if scale >= 1.5 {
		v.KeyCellH = 2
	}

	v.KeyboardH = 5 * v.KeyCellH
	if v.KeyCellH > 1 {
		v.KeyboardH += 4
	}

	v.TextRows = h - v.KeyboardH - 3
	if v.TextRows < 1 {
		v.TextRows = 1
	}
}