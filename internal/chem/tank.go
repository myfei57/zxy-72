package chem

type ChemicalTank struct {
	Level float64
}

func (t *ChemicalTank) Draw(amount float64) {
	t.Level -= amount
}

func (t *ChemicalTank) Refill(amount float64) {
	t.Level += amount
}
