package intake

type Gate struct {
	Open bool
}

func (g *Gate) OpenGate() {
	g.Open = true
}

func (g *Gate) CloseGate() {
	g.Open = false
}
