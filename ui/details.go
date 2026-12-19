package ui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/KarthikUdyawar/habit-tracker/db"
	"github.com/KarthikUdyawar/habit-tracker/models"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// detailsVisible reports whether the "Log details" button is shown on a card:
// only for a habit done today that is not archived.
func detailsVisible(hs models.HabitWithStats) bool {
	return hs.DoneToday && !hs.Archived
}

// showDetailsDialog opens a modal form for today's value and note. The form
// is a dialog rather than fields on the card, because text fields inside the
// scrolling list blocked the mouse wheel.
func showDetailsDialog(store *db.Store, w fyne.Window, hs models.HabitWithStats, onSave func()) {
	value, note, err := store.GetTodayLog(hs.ID)
	if err != nil {
		dialog.ShowError(err, w)
		return
	}

	valueEntry := widget.NewEntry()
	valueEntry.SetPlaceHolder("e.g. 5.2 (optional)")
	if value != 0 {
		valueEntry.SetText(strconv.FormatFloat(value, 'f', -1, 64))
	}

	noteEntry := widget.NewEntry()
	noteEntry.SetPlaceHolder("Note (optional)")
	noteEntry.SetText(note)

	items := []*widget.FormItem{
		{Text: "Value", Widget: valueEntry},
		{Text: "Note", Widget: noteEntry},
	}

	dialog.NewForm("Today's details: "+hs.Name, "Save", "Cancel", items, func(ok bool) {
		if !ok {
			return
		}
		v, err := parseValue(valueEntry.Text)
		if err != nil {
			dialog.ShowError(err, w)
			return
		}
		today := time.Now().Format("2006-01-02")
		if err := store.SetLogDetails(hs.ID, today, v, strings.TrimSpace(noteEntry.Text)); err != nil {
			dialog.ShowError(err, w)
			return
		}
		onSave()
	}, w).Show()
}

// parseValue treats blank input as 0 and rejects anything that is not a number.
func parseValue(s string) (float64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("value must be a number, got %q", s)
	}
	return v, nil
}
