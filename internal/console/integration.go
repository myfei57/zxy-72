package console

import (
	"desalplant/internal/brine"
	"desalplant/internal/chem"
	"desalplant/internal/intake"
	"desalplant/internal/ns"
	"desalplant/internal/pump"
)

func (p *Plant) IntegrationReport() map[string]any {
	p.chemTank.Refill(2)
	p.doser.SetDoseRate(chem.DoseRate{PPM: 2.5})
	doseTarget := p.doser.TargetDose(80, 2.5)

	gateInterlock := intake.GateInterlock{Enabled: true}
	gateOpened := p.gate.Interlocked(&gateInterlock, 10)
	p.gate.CloseGate()

	cycle := p.media.StartBackwash(80)
	p.media.FinishBackwash()
	mediaReady := p.media.Ready()
	p.rack.Clean()

	rejected := p.permeate.RejectVolume(52)
	arrayCount := p.array.Count()
	arrayStages := p.array.StageSensors("stage1")
	p.recovery.UpdateRate(46)

	tripPump := pump.New()
	tripPump.Trip("manual")
	tripReason := tripPump.TripReason()
	idlePump := pump.New()
	idlePump.Idle()

	valve := brine.NewValve()
	valve.SetEmergency()
	valve.ReleaseEmergency()
	emergencyFlow := p.brineStream.EmergencyFlow()

	storeKeys := p.store.List("")
	storeCount := p.store.Count()
	storeExport := p.store.Export()
	storeChecksum := p.store.Checksum()
	storeValid := p.store.Verify(storeChecksum)

	telemetry := p.Telemetry()
	latestFlow, hasFlow := telemetry.Latest("feed_flow")

	metrics := ns.NewMetrics()
	metrics.Inc("integration")
	metrics.Add("integration", 2)
	metrics.Set("integration", 1)
	metrics.Observe("integration", 1)
	metricGet := metrics.Get("integration")
	metricGauge := metrics.Gauge("integration")
	metricAverage := metrics.Average("integration")

	severity := ns.SeverityInfo
	severityText := severity.String()

	tankLevel := p.tankSet.Level()

	return map[string]any{
		"dose_target":      doseTarget,
		"gate_opened":      gateOpened,
		"backwash_drop":    cycle.PressureDrop,
		"media_ready":      mediaReady,
		"rejected_volume":  rejected,
		"array_count":      arrayCount,
		"stage_sensors":    arrayStages,
		"trip_reason":      tripReason,
		"emergency_flow":   emergencyFlow,
		"store_keys":       storeKeys,
		"store_count":      storeCount,
		"store_export":     len(storeExport),
		"store_valid":      storeValid,
		"latest_flow":      latestFlow,
		"has_flow":         hasFlow,
		"metric_get":       metricGet,
		"metric_gauge":     metricGauge,
		"metric_average":   metricAverage,
		"severity_text":    severityText,
		"tank_level":       tankLevel,
		"idle_stopped":     idlePump.Stopped,
	}
}
