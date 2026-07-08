package response

import "testing"

func TestMaskPhone(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"13800138000", "138****8000"},
		{"1381234", "1381234"},
		{"", ""},
		{"123", "123"},
		{"13812345678", "138****5678"},
	}

	for _, tc := range tests {
		got := MaskPhone(tc.input)
		if got != tc.expected {
			t.Errorf("MaskPhone(%q) = %q, want %q", tc.input, got, tc.expected)
		}
	}
}
