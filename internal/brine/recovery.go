package brine

import "desalplant/internal/ro"

func (v *Valve) RecoverAlarm(r *ro.Recovery) {
	r.ClearAlarm()
}
