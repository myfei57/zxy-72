package flush

type Flusher struct {
	Started   bool
	Effective bool
}

func (f *Flusher) Start(pumpRunning bool) bool {
	f.Started = true
	f.Effective = pumpRunning
	return pumpRunning
}
