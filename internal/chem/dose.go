package chem

import "desalplant/internal/intake"

type Doser struct {
	Dosing bool
}

func (d *Doser) Start(feed *intake.Feed) error {
	d.Dosing = true
	feed.SetChemActive(true)
	return nil
}

func (d *Doser) Stop(feed *intake.Feed) error {
	// Stop the feed water first so that the still-flowing stream flushes
	// residual antiscalant out of the line before the doser is switched
	// off. Stopping the antiscalant pump while the feed is still flowing
	// is forbidden: the residual chemical would be left in the line and
	// scale the membrane. Only after the feed has stopped may the doser
	// be de-energized.
	feed.StopFeed()
	d.Dosing = false
	feed.SetChemActive(false)
	return nil
}
