package flush

import "errors"

var errPumpAlreadyStopped = errors.New("pump already stopped")

type StopGate struct {
	pumpRunning bool
	flushed     bool
}

func NewStopGate(running bool) *StopGate {
	return &StopGate{pumpRunning: running}
}

func (g *StopGate) Flush(f *Flusher) error {
	if !g.pumpRunning {
		return errPumpAlreadyStopped
	}
	f.Start(true)
	g.flushed = true
	return nil
}

func (g *StopGate) Flushed() bool {
	return g.flushed
}

type Flusher struct {
	Started   bool
	Effective bool
}

func (f *Flusher) Start(pumpRunning bool) bool {
	f.Started = true
	f.Effective = pumpRunning
	return pumpRunning
}
