package ui

import (
	"habit-tracker/db"
	"habit-tracker/models"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func ShowHabitForm(store *db.Store, w fyne.Window, existing *models.Habit, onSave func()) {
	nameEntry := widget.NewEntry()
	nameEntry.SetPlaceHolder("Habit name (e.g. Exercise, Read, Meditate)")

	descEntry := widget.NewMultiLineEntry()
	descEntry.SetPlaceHolder("Optional description")
	descEntry.SetMinRowsVisible(2)

	colorSelect := widget.NewSelect([]string{
		"#4CAF50", // green
		"#2196F3", // blue
		"#FF9800", // orange
		"#E91E63", // pink
		"#9C27B0", // purple
		"#00BCD4", // cyan
		"#FF5722", // deep orange
	}, nil)
	colorSelect.SetSelected("#4CAF50")

	title := "Add Habit"
	if existing != nil {
		title = "Edit Habit"
		nameEntry.SetText(existing.Name)
		descEntry.SetText(existing.Description)
		colorSelect.SetSelected(existing.Color)
	}

	var d dialog.Dialog

	form := &widget.Form{
		Items: []*widget.FormItem{
			{Text: "Name", Widget: nameEntry},
			{Text: "Description", Widget: descEntry},
			{Text: "Color", Widget: colorSelect},
		},
		OnSubmit: func() {
			color := colorSelect.Selected
			if color == "" {
				color = "#4CAF50"
			}

			var err error
			if existing == nil {
				_, err = store.CreateHabit(nameEntry.Text, descEntry.Text, color)
			} else {
				err = store.UpdateHabit(existing.ID, nameEntry.Text, descEntry.Text, color)
			}
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			d.Hide()
			onSave()
		},
		OnCancel: func() { d.Hide() },
	}

	d = dialog.NewCustom(title, "Close", container.NewPadded(form), w)
	d.Resize(fyne.NewSize(340, 320))
	d.Show()
}
