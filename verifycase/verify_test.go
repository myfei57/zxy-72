package verifycase

import (
	"testing"

	"desalplant/internal/brine"
	"desalplant/internal/ro"
)

func TestDspRecoveryLatchRelease(t *testing.T) {
	valve := brine.NewValve()
	valve.Emergency = true
	recovery := &ro.Recovery{Alarm: true}
	valve.RecoverAlarm(recovery)
	if valve.Emergency {
		t.Fatalf("brine valve stayed emergency after recovery alarm cleared")
	}
}
