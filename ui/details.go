package ui

import "habit-tracker/models"

// detailsVisible reports whether the value and note editor is shown:
// only for a habit done today that is not archived.
func detailsVisible(hs models.HabitWithStats) bool {
	return hs.DoneToday && !hs.Archived
}
