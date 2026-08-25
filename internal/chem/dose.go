package chem

import (
	"errors"

	"desalplant/internal/intake"
)

type Doser struct {
	Dosing bool
}

func (d *Doser) Start(feed *intake.Feed) error {
	d.Dosing = true
	feed.SetChemActive(true)
	return nil
}

func (d *Doser) Stop(feed *intake.Feed) error {
	if err := feed.BeginShutdown(); err != nil {
		return err
	}
	if !feed.Flushing() {
		return errFeedStoppedBeforeFlush
	}
	feed.StopFeed()
	if feed.Scaled {
		return errResidualScaled
	}
	d.Dosing = false
	feed.SetChemActive(false)
	return nil
}

var (
	errFeedStoppedBeforeFlush = errors.New("feed stopped before chemical flush")
	errResidualScaled         = errors.New("residual antiscalant scaled membrane")
)
