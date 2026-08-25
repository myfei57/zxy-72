package console

import (
	"desalplant/internal/brine"
	"desalplant/internal/chem"
	"desalplant/internal/filter"
	"desalplant/internal/flush"
	"desalplant/internal/intake"
	"desalplant/internal/ns"
	"desalplant/internal/pump"
	"desalplant/internal/ro"
	"desalplant/internal/tank"
)

func (p *Plant) Report() map[string]any {
	metrics := ns.NewMetrics()
	metrics.Inc("report")
	metrics.Set("supply", p.hpPump.Supply)
	metrics.Observe("recovery", p.brineStream.Recover(p.hpPump.Pressure))

	grade := p.permeate.Grade()
	safe := p.permeate.Safe(300)

	curve := pump.NewCurve(
		pump.CurvePoint{Power: 20, Flow: 14},
		pump.CurvePoint{Power: 50, Flow: 38},
		pump.CurvePoint{Power: 80, Flow: 62},
	)
	fitted := p.hpPump.FittedFlow(curve, 55)

	limit := brine.RecoveryLimit{Min: 30, Max: 55}
	recoveryPosition := p.valve.RecoveryPosition(p.brineStream.Recover(p.hpPump.Pressure), limit)

	schedule := intake.CleanSchedule{Interval: 600, Last: 100}
	cleanDue := p.intakePump.CleanDue(schedule, 500)

	mediaAge := filter.MediaAge{Days: 90, Limit: 120}
	ageExpired := p.media.Age(mediaAge)

	transfer := tank.Transfer{From: "tank-a", To: "tank-b", Amount: 10}
	transferErr := p.tankSet.Transfer(transfer)

	history := chem.DoseHistory{}
	history.Record(12)
	history.Record(14)

	stages := []flush.Stage{
		{Name: "pre-rinse", Seconds: 15},
		{Name: "chemical-rinse", Seconds: 20},
		{Name: "post-rinse", Seconds: 15},
	}
	plan := p.flusher.Plan(stages)
	valid := plan.Valid()
	program := flush.NewProgram(stages)
	program.Advance()
	program.Advance()
	complete := program.Complete()

	checksum := p.store.Checksum()
	summary := p.recorder.Summary()
	recent := p.recorder.Recent("start", 5)

	vessel := ro.PressureVessel{Elements: 7, Active: 7}
	polarization := ro.ConcentrationPolarization{Feed: 35, Brine: 41}

	return map[string]any{
		"metrics":           metrics.Snapshot(),
		"grade":             grade,
		"safe":              safe,
		"fitted_flow":       fitted,
		"recovery_position": recoveryPosition,
		"clean_due":         cleanDue,
		"media_age_expired": ageExpired,
		"transfer_error":    transferErr != nil,
		"dose_average":      history.Average(),
		"flush_valid":       valid,
		"flush_complete":    complete,
		"store_checksum":    checksum,
		"event_summary":     summary,
		"recent_start":      recent,
		"vessel_packed":     vessel.Packed(),
		"polarization":      polarization.Factor(),
	}
}
