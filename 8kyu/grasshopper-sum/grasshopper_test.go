package grasshoppersum

import "testing"

func TestGrasshopper(t *testing.T) {
	tests := [...][2]int{
		{1, 1},
		{8, 36},
		{22, 253},
		{100, 5050},
		{213, 22791},
	}
	for _, test := range tests {
		init := test[0]
		want := test[1]
		got := Grasshopper(init)
		if got != want {
			t.Errorf("Grasshopper(%d): got %d want %d", init, got, want)
		}
	}
}
