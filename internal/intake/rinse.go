package intake

import "desalplant/internal/filter"

type IntakePump struct {
	Running bool
	Stopped bool
}

func (p *IntakePump) Start() {
	p.Running = true
	p.Stopped = false
}

func (p *IntakePump) Shutdown(r *filter.Rack) error {
	p.Running = false
	p.Stopped = true
	r.Rinse(p.Running)
	return nil
}
