package ui

import (
	"fmt"

	"github.com/KarthikUdyawar/habit-tracker/db"
	"github.com/KarthikUdyawar/habit-tracker/models"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

const analyseWindowDays = 30

// formatPercent renders a 0–1 rate as a whole-number percentage.
func formatPercent(rate float64) string {
	return fmt.Sprintf("%.0f%%", rate*100)
}

// fillAnalyse rebuilds the Analyse tab: one card per active habit.
func fillAnalyse(list *fyne.Container, store *db.Store) {
	list.Objects = nil
	items, err := store.ListWithStats()
	switch {
	case err != nil:
		list.Add(widget.NewLabel("Error loading analysis: " + err.Error()))
	case len(items) == 0:
		empty := widget.NewLabel("No habits to analyse yet.")
		empty.Alignment = fyne.TextAlignCenter
		list.Add(empty)
	default:
		for _, hs := range items {
			list.Add(analyseCard(store, hs))
		}
	}
	list.Refresh()
}

func analyseCard(store *db.Store, hs models.HabitWithStats) fyne.CanvasObject {
	name := widget.NewLabel(hs.Name)
	name.TextStyle = fyne.TextStyle{Bold: true}

	rateText := fmt.Sprintf("Completion (%d days): unavailable", analyseWindowDays)
	if rate, err := store.CompletionRate(hs.ID, analyseWindowDays); err == nil {
		rateText = fmt.Sprintf("Completion (%d days): %s", analyseWindowDays, formatPercent(rate))
	}

	streak := widget.NewLabel(fmt.Sprintf("Current streak: %d days", hs.CurrentStreak))

	return widget.NewCard("", "", container.NewVBox(name, widget.NewLabel(rateText), streak))
}
