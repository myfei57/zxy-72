package flush

type History struct {
	Runs         int
	TotalSeconds int
}

func (h *History) Record(plan FlushPlan) {
	h.Runs++
	h.TotalSeconds += plan.TotalSeconds()
}

func (h History) AverageSeconds() float64 {
	if h.Runs == 0 {
		return 0
	}
	return float64(h.TotalSeconds) / float64(h.Runs)
}
