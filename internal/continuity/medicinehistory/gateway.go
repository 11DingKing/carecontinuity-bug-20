package medicinehistory

type Coordinator struct{ history *History }

func NewCoordinator(values []int) *Coordinator {
	return &Coordinator{history: NewHistory(values, ImportPolicy{Mode: "trusted", RetainInput: true})}
}
func (c *Coordinator) Snapshot() []int { return c.history.Values() }
