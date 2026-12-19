package ui

import "testing"

func TestFormatPercent(t *testing.T) {
	cases := []struct {
		rate float64
		want string
	}{
		{0, "0%"},
		{2.0 / 30.0, "7%"},
		{0.5, "50%"},
		{1, "100%"},
	}
	for _, tc := range cases {
		if got := formatPercent(tc.rate); got != tc.want {
			t.Errorf("formatPercent(%v) = %q, want %q", tc.rate, got, tc.want)
		}
	}
}
