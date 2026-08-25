package intake

type GateInterlock struct {
	Enabled bool
}

func (g *GateInterlock) CanOpen(pressure float64) bool {
	if g.Enabled && pressure > 40 {
		return false
	}
	return true
}
