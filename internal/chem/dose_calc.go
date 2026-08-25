package chem

type DoseHistory struct {
	Total float64
	Count int
}

func (h *DoseHistory) Record(volume float64) {
	h.Total += volume
	h.Count++
}

func (h DoseHistory) Average() float64 {
	if h.Count == 0 {
		return 0
	}
	return h.Total / float64(h.Count)
}
