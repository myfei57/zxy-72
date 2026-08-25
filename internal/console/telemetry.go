package console

import (
	"desalplant/internal/ns"
	"desalplant/internal/pump"
	"desalplant/internal/ro"
)

func (p *Plant) Telemetry() ns.Telemetry {
	t := ns.Telemetry{}
	check := &ro.FlowCheck{}
	t.Add("feed_flow", check.Measure(p.membrane))
	p.screen.Measure(96, 82)
	t.Add("screen_delta", p.screen.Delta)
	t.Add("brine_recovery", p.brineStream.Recover(p.hpPump.Pressure))
	curve := pump.NewCurve(
		pump.CurvePoint{Power: 20, Flow: 14},
		pump.CurvePoint{Power: 50, Flow: 38},
		pump.CurvePoint{Power: 80, Flow: 62},
	)
	t.Add("operating_flow", p.hpPump.OperatingPoint(curve, 60))
	t.Add("permeate_flow", p.permeate.MeasureFlow(52).FlowRate)
	t.Add("supply", p.hpPump.Supply)
	return t
}

func (p *Plant) Diagnostics() map[string]any {
	return map[string]any{
		"backwash_pressure_drop": p.media.PressureDrop(80),
		"rack":                   p.rack.Inspect(),
		"array_sensors":          p.array.Sensors(),
		"recovery_rate":          p.recovery.Rate(),
		"gate_can_open":          p.interlock.CanOpen(p.hpPump.Pressure),
	}
}
