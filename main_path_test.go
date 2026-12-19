package main

import (
	"path/filepath"
	"testing"
)

func TestResolveDBPath(t *testing.T) {
	cases := []struct {
		name, goos, androidRoot, home, want string
	}{
		{"desktop uses home", "linux", "/fyne/root", "/home/u", filepath.Join("/home/u", ".habit-tracker", "habits.db")},
		{"android uses storage root", "android", "/data/files", "/home/u", filepath.Join("/data/files", "habits.db")},
		{"android without root falls back to home", "android", "", "/home/u", filepath.Join("/home/u", ".habit-tracker", "habits.db")},
		{"no home falls back to cwd", "linux", "", "", "habits.db"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolveDBPath(tc.goos, tc.androidRoot, tc.home); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
