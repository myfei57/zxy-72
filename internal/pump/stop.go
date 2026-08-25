package pump

import (
	"errors"

	"desalplant/internal/flush"
)

// ErrFlushNotEffective is returned when the membrane flush could not be
// confirmed effective before stopping the high-pressure pump. Stopping the
// pump in that state leaves brine-side salts to crystallize on the membrane
// surface, so the pump is left running and the shutdown must be retried.
var ErrFlushNotEffective = errors.New("membrane flush not effective before pump stop")

func (p *Pump) Stop(f *flush.Flusher) error {
	// The flush must run while the high-pressure pump is still running: it
	// only becomes effective against an active pump. If the pump were stopped
	// first, the flush would read pump state as "already stopped", never take
	// effect, and leave brine-side salts to crystallize on the membrane.
	//
	// p.Running is set true by the start transition (see Ramp). Guard against a
	// pump that was never started, or already stopped, by refusing to flush in
	// that state rather than silently stopping.
	if !p.Running {
		return ErrFlushNotEffective
	}

	f.Start(p.Running)
	if !f.Effective {
		// Flush did not take effect. Leave the pump running so the shutdown can
		// be retried; do not stop the pump against an unflushed membrane.
		return ErrFlushNotEffective
	}

	// The flush has taken effect, so it is now safe to stop the pump.
	p.Running = false
	p.Stopped = true
	return nil
}
