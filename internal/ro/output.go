package ro

type Output struct {
	ActualFlow float64
}

func (o *Output) Check(efficiency float64, power float64) float64 {
	expected := efficiency * power
	o.ActualFlow = expected
	return expected
}
