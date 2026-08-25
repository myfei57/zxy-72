package brine

func (v *Valve) OpenValve() {
	v.Open = true
}

func (v *Valve) Pressurize(pressure float64) {
	if pressure > 0 && !v.Open {
		v.Stressed = true
	}
}
