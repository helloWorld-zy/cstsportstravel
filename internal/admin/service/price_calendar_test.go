package service

import "testing"

func TestApplyFormula(t *testing.T) {
	tests := []struct {
		name       string
		price      int
		multiplier float64
		offset     int
		expected   int
	}{
		{"identity", 1000, 1.0, 0, 1000},
		{"double", 1000, 2.0, 0, 2000},
		{"offset", 1000, 1.0, 50, 1050},
		{"rounding", 1000, 1.005, 0, 1005},
		{"rounding up", 999, 1.006, 0, 1005},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := applyFormula(tc.price, tc.multiplier, tc.offset)
			if got != tc.expected {
				t.Errorf("applyFormula(%d, %v, %d) = %d, want %d", tc.price, tc.multiplier, tc.offset, got, tc.expected)
			}
		})
	}
}
