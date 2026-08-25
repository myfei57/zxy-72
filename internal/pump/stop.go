package pump

import "desalplant/internal/flush"

func (p *Pump) Stop(f *flush.Flusher) error {
	p.Running = false
	p.Stopped = true
	f.Start(p.Running)
	return nil
}
