package console

import (
	"desalplant/internal/brine"
	"desalplant/internal/chem"
	"desalplant/internal/flush"
	"desalplant/internal/intake"
	"desalplant/internal/pump"
	"desalplant/internal/ro"
	"desalplant/internal/tank"
)

func (p *Plant) RunRampProfile() map[string]any {
	profile := pump.RampProfile{From: 0, To: 60, Step: 5}
	pressure := p.hpPump.RampProfile(profile)
	return map[string]any{"pressure": pressure, "held": p.hpPump.Hold(pressure)}
}

func (p *Plant) RunBackwashCheck() map[string]any {
	drop := p.media.PressureDrop(80)
	needs := p.media.NeedsBackwash(drop, 20)
	schedule := p.media.Schedule(120)
	return map[string]any{
		"pressure_drop": drop,
		"needs_backwash": needs,
		"due":            schedule.Due(180),
	}
}

func (p *Plant) RunFeedRamp() map[string]any {
	ramp := intake.FeedRamp{From: 0, To: 80}
	flow := p.intakePump.RampFeed(ramp)
	// Deliver the ramped flow to the feed path so the high-pressure pump flow
	// gate measures real flow at start. Without this the gate would read a
	// stale value and pressure could be built before flow arrives; retrying
	// Start after ramping is the supported way to bring flow up.
	p.feed.SetFlow(flow)
	cleaned := p.intakePump.ScreenClean(p.screen, 30)
	return map[string]any{"flow": flow, "screen_cleaned": cleaned}
}

func (p *Plant) RunRecoveryControl() map[string]any {
	target := brine.RecoveryTarget{Setpoint: 45, Actual: p.brineStream.Recover(p.hpPump.Pressure)}
	position := p.valve.PositionFor(target.Actual)
	return map[string]any{
		"deviation": target.Deviation(),
		"position":  position,
		"emergency": p.valve.Emergency,
	}
}

func (p *Plant) RunFlushProgram() map[string]any {
	stages := []flush.Stage{
		{Name: "pre-rinse", Seconds: 15},
		{Name: "chemical-rinse", Seconds: 20},
		{Name: "post-rinse", Seconds: 15},
	}
	program := flush.NewProgram(stages)
	program.Advance()
	program.Advance()
	return map[string]any{
		"remaining": program.Remaining(),
		"total":     p.flusher.Plan(stages).TotalSeconds(),
	}
}

func (p *Plant) RunDosingControl() map[string]any {
	profile := chem.DosingProfile{Rate: 2.5, Flow: 80}
	volume := p.doser.DoseVolume(profile, 3600)
	setpoint := p.doser.Setpoint(80, 2.5)
	return map[string]any{"volume": volume, "setpoint": setpoint, "dosing": p.doser.Dosing}
}

func (p *Plant) RunHydraulics() map[string]any {
	flux := ro.Flux{Permeate: 52, Area: 36}
	vessel := ro.PressureVessel{Elements: 7, Active: 7}
	polarization := ro.ConcentrationPolarization{Feed: 35, Brine: 41}
	return map[string]any{
		"lmh":               flux.LMH(),
		"recovery_percent":  p.membrane.Recovery(80),
		"vessel_packed":     vessel.Packed(),
		"vessel_dead_end":   vessel.DeadEnd(),
		"polarization":      polarization.Factor(),
	}
}

func (p *Plant) RunTankLevel() map[string]any {
	band := tank.LevelBand{Low: 20, High: 85}
	previous := p.level.Percent
	p.level.Fill(72)
	return map[string]any{
		"level":    p.level.Percent,
		"within":   p.level.Within(band),
		"trend":    p.level.Trend(previous),
		"active":   p.tankSet.ActiveID(),
		"capacity": p.product.Capacity(1000),
	}
}
