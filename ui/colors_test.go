package ui

import "testing"

func TestColorNameRoundTrip(t *testing.T) {
	hex, ok := hexForColor("Blue")
	if !ok || hex != "#2196F3" {
		t.Fatalf("hexForColor(Blue) = %q, %v; want #2196F3, true", hex, ok)
	}

	name, ok := colorNameForHex("#2196F3")
	if !ok || name != "Blue" {
		t.Errorf("colorNameForHex(#2196F3) = %q, %v; want Blue, true", name, ok)
	}
}

func TestUnknownColorIsRejected(t *testing.T) {
	if _, ok := hexForColor("Chartreuse"); ok {
		t.Error("hexForColor(Chartreuse): got ok, want not ok")
	}
	if _, ok := colorNameForHex("#000000"); ok {
		t.Error("colorNameForHex(#000000): got ok, want not ok")
	}
}

func TestColorOptionsAreNamesNotHex(t *testing.T) {
	for _, name := range colorOptions() {
		if name == "" || name[0] == '#' {
			t.Errorf("colorOptions contains non-name %q", name)
		}
	}
}
