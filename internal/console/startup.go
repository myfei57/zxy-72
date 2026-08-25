package console

import (
	"desalplant/internal/ro"
)

func (p *Plant) SelfTest() map[string]any {
	startErr := p.Start()
	produceErr := p.Produce()

	batch := ro.Batch{ID: "b-1001", Permeate: 52, Conductivity: 120}
	acceptable := batch.Acceptable(300)
	yield := batch.Yield(80)
	blend := batch.Blend(ro.Batch{Permeate: 48, Conductivity: 160}, 0.25)

	run := p.hpPump.RecordRun(60, 46)
	energy := run.SpecificEnergy()
	stable := run.Stable(5)

	telemetry := p.Telemetry()
	diagnostics := p.Diagnostics()
	report := p.Report()
	summary := p.Summary()
	audit := p.AuditReport()
	integration := p.IntegrationReport()

	shutdownErr := p.Shutdown()

	return map[string]any{
		"start_error":    startErr != nil,
		"produce_error":  produceErr != nil,
		"shutdown_error": shutdownErr != nil,
		"acceptable":     acceptable,
		"yield":          yield,
		"blend":          blend,
		"specific_energy": energy,
		"run_stable":     stable,
		"telemetry":      telemetry,
		"diagnostics":    diagnostics,
		"report":         report,
		"summary":        summary,
		"audit":          audit,
		"integration":    integration,
	}
}
