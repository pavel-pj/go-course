package main

import "testing"

func TestAdd(t *testing.T) {

	tests := []struct {
		name   string
		a, b   int
		wanted int
	}{
		{name: "success", a: 1, b: 6, wanted: 7},
		{name: "positive numbers", a: 2, b: 3, wanted: 5},
		{"zeros", 0, 0, 0},
		{"negative", -1, -2, -3},
		{"mixed", -1, 2, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := Add(tt.a, tt.b)
			if res != tt.wanted {
				t.Errorf("Add(%d, %d) = %d, хотели %d",
					tt.a, tt.b, res, tt.wanted)
			}
		})

	}

}
