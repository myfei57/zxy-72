package pump

type Pump struct {
	Running    bool
	Stopped    bool
	Pressure   float64
	Supply     float64
	Stalled    bool
	efficiency float64
	tripReason string
}

func New() *Pump {
	return &Pump{efficiency: 1.0}
}
