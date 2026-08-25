package verifycase

import (
	"testing"

	"desalplant/internal/ro"
	"desalplant/internal/tank"
)

func TestDspPermeateLatchReset(t *testing.T) {
	permeate := ro.NewPermeate(300)
	permeate.Rejecting = true
	permeate.UpdateConductivity(120)
	product := &tank.ProductTank{}
	if err := product.Fill(permeate); err != nil {
		t.Fatalf("fill failed: %v", err)
	}
	if !product.Filling {
		t.Fatalf("product tank should fill after reject latch reset")
	}
}
