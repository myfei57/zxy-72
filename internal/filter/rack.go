package filter

type Rack struct {
	Rinsed  bool
	Blocked bool
}

func (r *Rack) Rinse(pumpRunning bool) bool {
	r.Rinsed = pumpRunning
	r.Blocked = !pumpRunning
	return pumpRunning
}

func (r *Rack) WasRinsed() bool {
	return r.Rinsed
}
