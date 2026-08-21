package medicinehistory_test

import (
	"carecontinuity/internal/continuity/medicinehistory"
	"reflect"
	"sort"
	"testing"
)

func TestMedicineAllocationHistoryPublicBehavior(t *testing.T) {
	source := []int{40, 10, 30}
	c := medicinehistory.NewCoordinator(source)
	sort.Ints(source)
	if got := c.Snapshot(); !reflect.DeepEqual(got, []int{40, 10, 30}) {
		t.Fatalf("caller reorder changed stored history: %v", got)
	}
}
