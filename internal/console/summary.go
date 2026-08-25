package console

import (
	"desalplant/internal/pump"
)

func (p *Plant) Summary() map[string]any {
	curve := pump.BuildCurve([][2]float64{
		{20, 14},
		{50, 38},
		{80, 62},
	})
	reject := p.brineStream.RejectFlow(80)
	recoveryRate := p.brineStream.RecoveryRate(80)
	disposal := p.brineStream.DisposalVolume(80, 24)
	intakeFlow := p.intakePump.FlowRate(100)
	targetFlow := p.intakePump.TargetFlow(60)
	available := p.feed.Available(70)
	membraneAlarm := p.membrane.Alarm()
	needsClean := p.membrane.NeedsClean(18, 20)
	status := p.membrane.Status()

	return map[string]any{
		"curve_span":        curve.Span(),
		"curve_min_power":   curve.MinPower(),
		"curve_max_power":   curve.MaxPower(),
		"reject_flow":       reject,
		"recovery_rate":     recoveryRate,
		"disposal_volume":   disposal,
		"intake_flow":       intakeFlow,
		"target_flow":       targetFlow,
		"feed_available":    available,
		"membrane_alarm":    membraneAlarm,
		"needs_clean":       needsClean,
		"membrane_status":   status,
	}
}
