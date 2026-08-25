package tank

import (
	"errors"

	"desalplant/internal/ro"
)

var ErrPermeateRejected = errors.New("permeate rejected")

type ProductTank struct {
	Filling bool
	Dumping bool
}

func (t *ProductTank) Fill(p *ro.Permeate) error {
	if p.RejectingNow() || !p.ConductivityNormal() || !p.Recovered() {
		t.Dumping = true
		t.Filling = false
		return ErrPermeateRejected
	}
	t.Filling = true
	t.Dumping = false
	return nil
}
