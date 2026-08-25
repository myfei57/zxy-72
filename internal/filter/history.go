package filter

type BackwashHistory struct {
	Runs      int
	TotalDrop float64
}

func (h *BackwashHistory) Record(drop float64) {
	h.Runs++
	h.TotalDrop += drop
}

func (h BackwashHistory) AverageDrop() float64 {
	if h.Runs == 0 {
		return 0
	}
	return h.TotalDrop / float64(h.Runs)
}
