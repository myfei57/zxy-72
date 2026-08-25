package intake

import (
	"errors"

	"desalplant/internal/filter"
)

var ErrRinseFailed = errors.New("rack rinse failed")

type RinseGate struct {
	completed bool
}

func NewRinseGate() *RinseGate {
	return &RinseGate{}
}

func (g *RinseGate) Rinse(r *filter.Rack, running bool) error {
	if !running {
		return errors.New("intake pump not running during rinse")
	}
	if !r.Rinse(running) {
		return ErrRinseFailed
	}
	if !r.WasRinsed() {
		return ErrRinseFailed
	}
	g.completed = true
	return nil
}

func (g *RinseGate) Completed() bool {
	return g.completed
}

type IntakePump struct {
	Running bool
	Stopped bool
}

func (p *IntakePump) Start() {
	p.Running = true
	p.Stopped = false
}

func (p *IntakePump) Shutdown(r *filter.Rack) error {
	gate := NewRinseGate()
	if err := gate.Rinse(r, p.Running); err != nil {
		return err
	}
	if !gate.Completed() {
		return ErrRinseFailed
	}
	p.Running = false
	p.Stopped = true
	return nil
}
