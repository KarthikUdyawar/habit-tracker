package ui

import (
	"errors"
	"strings"
)

// palette maps display names to the hex values stored in the database.
// Order here is the order shown in the dropdown.
var palette = []struct {
	name string
	hex  string
}{
	{"Green", "#4CAF50"},
	{"Blue", "#2196F3"},
	{"Orange", "#FF9800"},
	{"Pink", "#E91E63"},
	{"Purple", "#9C27B0"},
	{"Cyan", "#00BCD4"},
	{"Deep Orange", "#FF5722"},
}

// defaultColorName is used for new habits and for stored colors outside the palette.
const defaultColorName = "Green"

func colorOptions() []string {
	names := make([]string, 0, len(palette))
	for _, c := range palette {
		names = append(names, c.name)
	}
	return names
}

func hexForColor(name string) (string, bool) {
	for _, c := range palette {
		if c.name == name {
			return c.hex, true
		}
	}
	return "", false
}

func colorNameForHex(hex string) (string, bool) {
	for _, c := range palette {
		if c.hex == hex {
			return c.name, true
		}
	}
	return "", false
}

// habitFormInput normalises raw form values: trims the name, rejects a blank
// name, and maps the color name to its hex code (default color if unknown).
func habitFormInput(name, colorName string) (string, string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", "", errors.New("please enter a habit name")
	}
	hex, ok := hexForColor(colorName)
	if !ok {
		hex, _ = hexForColor(defaultColorName)
	}
	return name, hex, nil
}
