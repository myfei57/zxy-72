package tank

type LevelHistory struct {
	Samples []float64
}

func (h *LevelHistory) Record(value float64) {
	h.Samples = append(h.Samples, value)
}

func (h *LevelHistory) Min() float64 {
	if len(h.Samples) == 0 {
		return 0
	}
	min := h.Samples[0]
	for _, value := range h.Samples {
		if value < min {
			min = value
		}
	}
	return min
}

func (h *LevelHistory) Max() float64 {
	if len(h.Samples) == 0 {
		return 0
	}
	max := h.Samples[0]
	for _, value := range h.Samples {
		if value > max {
			max = value
		}
	}
	return max
}

func (h *LevelHistory) Average() float64 {
	if len(h.Samples) == 0 {
		return 0
	}
	total := 0.0
	for _, value := range h.Samples {
		total += value
	}
	return total / float64(len(h.Samples))
}
