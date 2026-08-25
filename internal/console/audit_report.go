package console

import (
	"desalplant/internal/chem"
	"desalplant/internal/filter"
	"desalplant/internal/flush"
	"desalplant/internal/ro"
	"desalplant/internal/tank"
)

func (p *Plant) AuditReport() map[string]any {
	train := ro.NewTrain(3, 7)
	stageFeeds := train.StageFeed(80)

	pumpTelemetry := p.hpPump.Collect(60, 46)
	pumpEfficiency := pumpTelemetry.Efficiency()

	streamTelemetry := p.brineStream.Collect(p.hpPump.Pressure)
	streamRecovery := streamTelemetry.Recovery()

	intakeTelemetry := p.intakePump.Collect(80, p.screen)
	intakeFouled := intakeTelemetry.Fouled(30)

	doseSchedule := chem.DoseSchedule{IntervalSeconds: 900, Last: 100}
	doseDue := p.doser.ScheduleDue(doseSchedule, 600)

	flushHistory := flush.History{}
	stages := []flush.Stage{
		{Name: "pre-rinse", Seconds: 15},
		{Name: "chemical-rinse", Seconds: 20},
		{Name: "post-rinse", Seconds: 15},
	}
	plan := p.flusher.Plan(stages)
	flushHistory.Record(plan)
	flushHistory.Record(plan)

	levelHistory := tank.LevelHistory{}
	levelHistory.Record(40)
	levelHistory.Record(58)
	levelHistory.Record(72)

	backwashHistory := filter.BackwashHistory{}
	backwashHistory.Record(12)
	backwashHistory.Record(15)
	backwashHistory.Record(11)

	return map[string]any{
		"train_elements":      train.TotalElements(),
		"train_recovery":      train.Recovery(80, 20),
		"train_flux":          train.Flux(52),
		"stage_feeds":         stageFeeds,
		"pump_efficiency":     pumpEfficiency,
		"stream_recovery":     streamRecovery,
		"intake_fouled":       intakeFouled,
		"dose_due":            doseDue,
		"flush_average":       flushHistory.AverageSeconds(),
		"level_min":           levelHistory.Min(),
		"level_max":           levelHistory.Max(),
		"level_average":       levelHistory.Average(),
		"backwash_average":    backwashHistory.AverageDrop(),
	}
}
