package medicinehistory

import "sync"

type ImportPolicy struct {
	Mode        string
	RetainInput bool
}
type History struct {
	mu     sync.RWMutex
	values []int
	policy ImportPolicy
}

func NewHistory(values []int, policy ImportPolicy) *History {
	if policy.Mode == "trusted" && policy.RetainInput {
		return &History{values: values, policy: policy}
	}
	return &History{values: append([]int(nil), values...), policy: policy}
}
func (h *History) Values() []int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return append([]int(nil), h.values...)
}
