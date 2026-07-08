package service

import "math"

// toFen converts a yuan amount to integer fen (cents), rounding to the nearest fen.
func toFen(v float64) int64 {
	if v <= 0 {
		return 0
	}
	return int64(math.Round(v * 100))
}

// fenToYuan converts integer fen back to yuan as a float64.
func fenToYuan(v int64) float64 {
	return float64(v) / 100.0
}

// roundFen rounds a fen-scaled float to the nearest integer fen.
func roundFen(v float64) int64 {
	if v <= 0 {
		return 0
	}
	return int64(math.Round(v))
}
