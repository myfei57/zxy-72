package console

import (
	"desalplant/internal/audit"
	"desalplant/internal/brine"
	"desalplant/internal/chem"
	"desalplant/internal/filter"
	"desalplant/internal/flush"
	"desalplant/internal/intake"
	"desalplant/internal/ns"
	"desalplant/internal/pump"
	"desalplant/internal/ro"
	"desalplant/internal/store"
	"desalplant/internal/tank"
)

type Plant struct {
	state      ns.PlantState
	feed       *intake.Feed
	intakePump *intake.IntakePump
	gate       *intake.Gate
	media      *filter.MediaFilter
	rack       *filter.Rack
	doser      *chem.Doser
	chemTank   *chem.ChemicalTank
	membrane   *ro.Membrane
	permeate   *ro.Permeate
	array      *ro.MembraneArray
	output     *ro.Output
	recovery   *ro.Recovery
	valve      *brine.Valve
	hpPump     *pump.Pump
	flusher    *flush.Flusher
	rinse      *flush.RinseCycle
	tankSet    *tank.TankSet
	product    *tank.ProductTank
	level      *tank.Level
	screen     *intake.Screen
	interlock  *intake.GateInterlock
	brineStream *brine.BrineStream
	recorder   *audit.Recorder
	store      *store.Store
}

func NewPlant(storePath string) *Plant {
	s := store.Open(storePath)
	rec := audit.NewRecorder(s)
	feed := &intake.Feed{}
	return &Plant{
		state:      ns.StateIdle,
		feed:       feed,
		intakePump: &intake.IntakePump{},
		gate:       &intake.Gate{},
		media:      &filter.MediaFilter{},
		rack:       &filter.Rack{},
		doser:      &chem.Doser{},
		chemTank:   &chem.ChemicalTank{Level: 100},
		membrane:   ro.NewMembrane(0, 50),
		permeate:   ro.NewPermeate(300),
		array:      ro.NewArray(2),
		output:     &ro.Output{},
		recovery:   &ro.Recovery{},
		valve:      brine.NewValve(),
		hpPump:     pump.New(),
		flusher:    &flush.Flusher{},
		rinse:      &flush.RinseCycle{},
		tankSet:    tank.NewSet("tank-a", "tank-b"),
		product:    &tank.ProductTank{},
		level:      &tank.Level{},
		screen:     &intake.Screen{},
		interlock:  &intake.GateInterlock{Enabled: true},
		brineStream: &brine.BrineStream{Concentration: 0.6},
		recorder:   rec,
		store:      s,
	}
}

func (p *Plant) Start() error {
	p.gate.OpenGate()
	p.media.Backwash()
	p.intakePump.Start()
	p.feed.StartFeed()
	_ = p.doser.Start(p.feed)

	// Apply the live feed flow to the membrane train before gating on it.
	// The high-pressure pump must not build pressure until membrane feed flow
	// meets the minimum: pressurizing against insufficient flow leaks the
	// pressure vessel. The flow is whatever the feed ramp has delivered so far,
	// never a nominal value, so the gate reflects real flow. If flow is not yet
	// at the membrane minimum, return without building pressure; the operator
	// may ramp feed and retry Start once flow arrives.
	p.membrane.UpdateFlow(p.feed.Flow)
	check := &ro.FlowCheck{}
	check.Measure(p.membrane)
	if !check.Ready(p.membrane) {
		_ = p.recorder.Log("start", "membrane flow not ready, pressure build withheld")
		return ro.ErrFlowLow
	}

	if err := p.hpPump.Ramp(p.membrane, 60); err != nil {
		return err
	}
	if err := p.hpPump.RampPressure(p.valve, 60); err != nil {
		return err
	}
	p.state = ns.StateRunning
	return p.recorder.Log("start", "plant started")
}

func (p *Plant) Produce() error {
	check := &ro.FlowCheck{}
	check.Measure(p.membrane)
	p.permeate.UpdateConductivity(120)
	if err := p.product.Fill(p.permeate); err != nil {
		return err
	}
	p.output.Check(p.hpPump.Efficiency(), 100)
	p.level.Update(68)
	return p.recorder.Log("produce", "permeate produced")
}

func (p *Plant) Shutdown() error {
	_ = p.doser.Stop(p.feed)
	if err := p.hpPump.Stop(p.flusher); err != nil {
		return err
	}
	if err := p.intakePump.Shutdown(p.rack); err != nil {
		return err
	}
	p.state = ns.StateIdle
	return p.recorder.Log("shutdown", "plant stopped")
}

func (p *Plant) SwitchTank() error {
	if err := p.tankSet.Handoff(p.hpPump); err != nil {
		return err
	}
	return p.recorder.Log("switch", "product tank switched")
}

func (p *Plant) Maintain() error {
	p.array.Regroup(3)
	_ = p.hpPump.Differential(p.array, map[string]float64{"s3": 5.0})
	p.hpPump.Recalibrate(0.8)
	_ = p.output.Check(p.hpPump.Efficiency(), 100)
	p.recovery.Alarm = true
	p.valve.Emergency = true
	p.valve.RecoverAlarm(p.recovery)
	p.chemTank.Draw(0.1)
	p.rinse.Run()
	return p.recorder.Log("maintain", "maintenance completed")
}

func (p *Plant) Status() map[string]any {
	snapshot, _ := p.store.Snapshot()
	return map[string]any{
		"state":        p.state.String(),
		"feed_flowing": p.feed.Flowing,
		"feed_scaled":  p.feed.Scaled,
		"membrane":     p.membrane.String(),
		"valve_open":   p.valve.Open,
		"valve_stressed": p.valve.Stressed,
		"valve_emergency": p.valve.Emergency,
		"supply":       p.hpPump.Supply,
		"stalled":      p.hpPump.Stalled,
		"dumping":      p.product.Dumping,
		"filling":      p.product.Filling,
		"rack_blocked": p.rack.Blocked,
		"entries":      len(snapshot.Entries),
	}
}
