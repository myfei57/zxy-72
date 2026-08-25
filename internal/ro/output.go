package ro

type Output struct {
	ActualFlow float64
}

func (o *Output) Check(efficiency float64, power float64) float64 {
	if !validEfficiency(efficiency) {
		o.ActualFlow = 0
		return 0
	}
	expected := efficiency * power
	o.ActualFlow = expected
	return expected
}

func validEfficiency(efficiency float64) bool {
	return efficiency > 0 && efficiency <= 1
}
