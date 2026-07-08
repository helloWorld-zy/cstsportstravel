package domain

import "math"

// ToFen converts a yuan amount to integer fen (cents), rounding to the nearest fen.
func ToFen(v float64) int64 {
	if v <= 0 {
		return 0
	}
	return int64(math.Round(v * 100))
}

// FenToYuan converts integer fen back to yuan as a float64.
func FenToYuan(v int64) float64 {
	return float64(v) / 100.0
}

// RoundFen rounds a fen-scaled float to the nearest integer fen.
func RoundFen(v float64) int64 {
	if v <= 0 {
		return 0
	}
	return int64(math.Round(v))
}
