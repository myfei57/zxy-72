package brine

func (v *Valve) OpenValve() {
	if v.Emergency {
		return
	}
	v.Open = true
}

// ConfirmOpen reports whether the brine path is clear for pressurization.
func (v *Valve) ConfirmOpen() bool {
	return v.Open && !v.Emergency
}

func (v *Valve) Pressurize(pressure float64) {
	if pressure > 0 && !v.Open {
		v.Stressed = true
	}
}
