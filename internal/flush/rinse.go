package flush

type RinseCycle struct {
	Done bool
}

func (c *RinseCycle) Run() {
	c.Done = true
}
