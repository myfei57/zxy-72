package brine

import "errors"

var errValveNotOpen = errors.New("brine valve not open")

type ValveGate struct {
	open bool
}

func NewValveGate() *ValveGate {
	return &ValveGate{}
}

func (g *ValveGate) Open(v *Valve) error {
	v.OpenValve()
	g.open = v.Open
	if !g.open {
		return errValveNotOpen
	}
	return nil
}

func (g *ValveGate) Ready() bool {
	return g.open
}

func (v *Valve) OpenValve() {
	v.Open = true
}

func (v *Valve) Pressurize(pressure float64) {
	if pressure > 0 && !v.Open {
		v.Stressed = true
	}
}
