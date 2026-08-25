package intake

import "errors"

var errFeedAlreadyStopped = errors.New("feed already stopped")

type Feed struct {
	Flowing    bool
	ChemActive bool
	Scaled     bool
}

func (f *Feed) StartFeed() {
	f.Flowing = true
}

func (f *Feed) StopFeed() {
	f.Flowing = false
	f.Scaled = !f.ChemActive
}

func (f *Feed) SetChemActive(active bool) {
	f.ChemActive = active
}

func (f *Feed) BeginShutdown() error {
	if !f.Flowing {
		return errFeedAlreadyStopped
	}
	return nil
}

func (f *Feed) Flushing() bool {
	return f.Flowing && f.ChemActive
}
