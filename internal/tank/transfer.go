package tank

import "errors"

type Transfer struct {
	From   string
	To     string
	Amount float64
}

var ErrTransferFailed = errors.New("tank transfer failed")

func (s *TankSet) Transfer(t Transfer) error {
	if t.Amount <= 0 {
		return ErrTransferFailed
	}
	if _, ok := s.tanks[t.From]; !ok {
		return ErrTransferFailed
	}
	if _, ok := s.tanks[t.To]; !ok {
		return ErrTransferFailed
	}
	return nil
}

func (s *TankSet) Level() float64 {
	return float64(s.OpenCount())
}
