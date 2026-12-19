package walk

import "testing"

func TestArea_EmptyWhenAnEndComesFirst(t *testing.T) {
	if newArea(0, 0, 0, 0).Empty() || !newArea(1, 0, 0, 0).Empty() || !newArea(0, 1, 0, 0).Empty() {
		t.Error("Empty() is wrong")
	}
}
