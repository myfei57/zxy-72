package ro

type Train struct {
	Stages          int
	ElementsPerStage int
}

func NewTrain(stages int, elements int) Train {
	return Train{Stages: stages, ElementsPerStage: elements}
}

func (t Train) TotalElements() int {
	return t.Stages * t.ElementsPerStage
}

func (t Train) StageFeed(flow float64) []float64 {
	feeds := make([]float64, t.Stages)
	if t.Stages == 0 {
		return feeds
	}
	for i := range feeds {
		feeds[i] = flow * (1 - 0.08*float64(i))
	}
	return feeds
}

func (t Train) Recovery(flow float64, concentrate float64) float64 {
	if flow <= 0 {
		return 0
	}
	return (flow - concentrate) / flow * 100
}

func (t Train) Flux(permeate float64) float64 {
	area := float64(t.TotalElements())
	if area <= 0 {
		return 0
	}
	return permeate / area
}
