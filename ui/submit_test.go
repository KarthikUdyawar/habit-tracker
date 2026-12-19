package ui

import "testing"

func TestParseValue(t *testing.T) {
	cases := []struct {
		in      string
		want    float64
		wantErr bool
	}{
		{"", 0, false},
		{"   ", 0, false},
		{"5.2", 5.2, false},
		{"  3  ", 3, false},
		{"abc", 0, true},
	}
	for _, tc := range cases {
		got, err := parseValue(tc.in)
		if (err != nil) != tc.wantErr {
			t.Errorf("parseValue(%q) error = %v, wantErr %v", tc.in, err, tc.wantErr)
			continue
		}
		if got != tc.want {
			t.Errorf("parseValue(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestHabitFormInput(t *testing.T) {
	t.Run("trims name and maps color to hex", func(t *testing.T) {
		name, hex, err := habitFormInput("  Read  ", "Blue")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if name != "Read" || hex != "#2196F3" {
			t.Errorf("got name=%q hex=%q, want Read and #2196F3", name, hex)
		}
	})

	t.Run("blank name is rejected", func(t *testing.T) {
		for _, n := range []string{"", "   ", "\t"} {
			if _, _, err := habitFormInput(n, "Blue"); err == nil {
				t.Errorf("habitFormInput(%q): got nil error, want error", n)
			}
		}
	})

	t.Run("unknown color falls back to default", func(t *testing.T) {
		_, hex, err := habitFormInput("Read", "Chartreuse")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if hex != "#4CAF50" {
			t.Errorf("hex = %q, want default #4CAF50", hex)
		}
	})
}
