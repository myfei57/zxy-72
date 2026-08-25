package chem

import (
	"testing"

	"desalplant/internal/intake"
)

// TestStopFeedBeforeAntiscalant verifies the shutdown ordering fix: the feed
// water must be stopped before the antiscalant doser is switched off so that
// the still-flowing stream flushes residual chemical out of the line. If the
// doser stops first, the residual antiscalant sits in the line and the
// membrane scales (feed.Scaled becomes true).
func TestStopFeedBeforeAntiscalant(t *testing.T) {
	feed := &intake.Feed{}
	doser := &Doser{}

	// Mirror plant startup: feed on, then doser on.
	feed.StartFeed()
	if err := doser.Start(feed); err != nil {
		t.Fatalf("doser start: %v", err)
	}
	if !feed.Flowing || !feed.ChemActive || !doser.Dosing {
		t.Fatalf("preconditions not met: flowing=%v chemActive=%v dosing=%v",
			feed.Flowing, feed.ChemActive, doser.Dosing)
	}

	// Shutdown path used by console.Plant.Shutdown.
	if err := doser.Stop(feed); err != nil {
		t.Fatalf("doser stop: %v", err)
	}

	// The doser must be off and the feed stopped afterwards.
	if doser.Dosing {
		t.Fatalf("doser still dosing after stop")
	}
	if feed.ChemActive {
		t.Fatalf("chem still active after stop")
	}
	if feed.Flowing {
		t.Fatalf("feed still flowing after stop")
	}

	// The key assertion: no scaling. StopFeed() sets Scaled = !ChemActive;
	// because the feed is stopped while ChemActive is still true, Scaled must
	// remain false. The previous (buggy) ordering cleared ChemActive first,
	// which left Scaled = true.
	if feed.Scaled {
		t.Fatalf("membrane scaled during shutdown: feed stopped after antiscalant")
	}
}
