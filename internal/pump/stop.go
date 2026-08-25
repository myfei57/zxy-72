package pump

import (
	"errors"

	"desalplant/internal/flush"
)

var ErrFlushNotEffective = errors.New("membrane flush not effective")

func (p *Pump) Stop(f *flush.Flusher) error {
	gate := flush.NewStopGate(p.Running)
	if err := gate.Flush(f); err != nil {
		return err
	}
	if !gate.Flushed() {
		return ErrFlushNotEffective
	}
	p.Running = false
	p.Stopped = true
	return nil
}
