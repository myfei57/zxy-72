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
	d.Dosing = false
	feed.SetChemActive(false)
	feed.StopFeed()
	return nil
}
