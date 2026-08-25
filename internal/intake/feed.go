package intake

import "errors"

var errFeedAlreadyStopped = errors.New("feed already stopped")

type Feed struct {
	// Flow is the feed flow currently delivered toward the membrane train.
	// It is the value the high-pressure pump flow gate must verify before
	// pressurizing; it starts at zero and rises only as feed is ramped, so a
	// stale nominal value can never satisfy the gate on its own.
	Flow       float64
	Flowing    bool
	ChemActive bool
	Scaled     bool
}

// StartFeed opens the feed path. It does not itself deliver flow: flow arrives
// separately via SetFlow as the feed is ramped and may still be below the
// membrane minimum, so the high-pressure pump must re-verify flow before
// pressurizing. StartFeed is idempotent and preserves any flow already
// delivered, so an operator may retry Start once flow arrives.
func (f *Feed) StartFeed() {
	f.Flowing = true
}

// SetFlow records the feed flow now reaching the membrane train. It is
// non-destructive and may be called repeatedly as flow rises, so the
// high-pressure pump flow gate measures real flow rather than a stale value.
func (f *Feed) SetFlow(flow float64) {
	if flow < 0 {
		flow = 0
	}
	f.Flow = flow
}

func (f *Feed) StopFeed() {
	f.Flowing = false
	f.Flow = 0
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
