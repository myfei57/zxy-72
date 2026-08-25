package brine

import (
	"errors"

	"desalplant/internal/ro"
)

var errAlarmNotActive = errors.New("recovery alarm not active")

type RecoveryGate struct{}

func NewRecoveryGate() *RecoveryGate {
	return &RecoveryGate{}
}

func (g *RecoveryGate) Clear(r *ro.Recovery, v *Valve) error {
	if !r.Active() {
		return errAlarmNotActive
	}
	r.ClearAlarm()
	v.Emergency = false
	return nil
}

func (v *Valve) RecoverAlarm(r *ro.Recovery) {
	gate := NewRecoveryGate()
	if err := gate.Clear(r, v); err != nil {
		v.Emergency = true
		return
	}
	v.Emergency = false
}
