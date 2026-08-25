package intake

type Screen struct {
	Delta float64
}

func (s *Screen) Measure(upstream float64, downstream float64) {
	s.Delta = upstream - downstream
}

func (s *Screen) Fouled(limit float64) bool {
	return s.Delta > limit
}
