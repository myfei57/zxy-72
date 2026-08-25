package intake

func (p *IntakePump) FlowRate(speed float64) float64 {
	return speed * 0.8
}

func (p *IntakePump) TargetFlow(level float64) float64 {
	if level >= 80 {
		return 70
	}
	if level >= 50 {
		return 90
	}
	return 110
}

func (f *Feed) Available(required float64) bool {
	return f.Flowing && required > 0
}
