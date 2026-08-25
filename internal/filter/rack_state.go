package filter

type RackState struct {
	GrowthScore float64
	Blocked     bool
}

func (r *Rack) Inspect() RackState {
	growth := 0.0
	if r.Blocked {
		growth = 100
	}
	if !r.Rinsed {
		growth += 35
	}
	return RackState{GrowthScore: growth, Blocked: r.Blocked}
}

func (r *Rack) Clean() {
	r.Rinsed = true
	r.Blocked = false
}
