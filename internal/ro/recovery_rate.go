package ro

func (r *Recovery) UpdateRate(rate float64) {
	if r.Alarm {
		return
	}
	r.rate = rate
}

func (r *Recovery) Rate() float64 {
	return r.rate
}
