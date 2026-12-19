package ui

import (
	"testing"

	"github.com/KarthikUdyawar/habit-tracker/models"
)

func TestDetailsShownOnlyWhenDoneAndActive(t *testing.T) {
	cases := []struct {
		name string
		hs   models.HabitWithStats
		want bool
	}{
		{"done and active", models.HabitWithStats{DoneToday: true}, true},
		{"not done", models.HabitWithStats{DoneToday: false}, false},
		{"done but archived", models.HabitWithStats{DoneToday: true, Habit: models.Habit{Archived: true}}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := detailsVisible(tc.hs); got != tc.want {
				t.Errorf("detailsVisible = %v, want %v", got, tc.want)
			}
		})
	}
}
