package intake

type FeedRamp struct {
	From float64
	To   float64
}

func (p *IntakePump) RampFeed(profile FeedRamp) float64 {
	p.Running = true
	if profile.To < profile.From {
		return profile.From
	}
	return profile.To
}

func (p *IntakePump) ScreenClean(s *Screen, limit float64) bool {
	if !s.Fouled(limit) {
		return true
	}
	s.Delta = 0
	return true
}

func (g *Gate) Interlocked(interlock *GateInterlock, pressure float64) bool {
	if !interlock.CanOpen(pressure) {
		return false
	}
	g.OpenGate()
	return true
}
