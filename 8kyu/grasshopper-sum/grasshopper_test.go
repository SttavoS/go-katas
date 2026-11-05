package grasshoppersum

import "testing"

func TestGrasshopper(t *testing.T) {
	type grasshopper struct {
		init, expect int
	}

	tests := []grasshopper{
		{1, 1},
		{8, 36},
		{22, 253},
		{100, 5050},
		{213, 22791},
	}
	for _, item := range tests {
		result := Grasshopper(item.init)
		if result != item.expect {
			t.Errorf("Grasshopper(%d): got %d want %d", item.init, result, item.expect)
		}
	}
}
