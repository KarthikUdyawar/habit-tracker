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

	if existing != nil {
		nameEntry.SetText(existing.Name)
		descEntry.SetText(existing.Description)
		colorSelect.SetSelected(existing.Color)
	}

	form := &widget.Form{
		Items: []*widget.FormItem{
			{Text: "Name", Widget: nameEntry},
			{Text: "Description", Widget: descEntry},
			{Text: "Color", Widget: colorSelect},
		},
		OnSubmit: func() {
			name := nameEntry.Text
			if name == "" {
				dialog.ShowInformation("Missing name", "Please enter a habit name.", w)
				return
			}
			desc := descEntry.Text
			color := colorSelect.Selected
			if color == "" {
				color = "#4CAF50"
			}

			var err error
			if existing == nil {
				_, err = store.CreateHabit(name, desc, color)
			} else {
				err = store.UpdateHabit(existing.ID, name, desc, color)
			}
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			onSave()
			// close dialog is handled by the dialog itself after submit in some versions;
			// we rely on the caller refreshing.
		},
		OnCancel: func() {},
	}

	title := "Add Habit"
	if existing != nil {
		title = "Edit Habit"
	}

	d := dialog.NewCustom(title, "Close", container.NewPadded(form), w)
	d.Resize(fyne.NewSize(340, 320))
	d.Show()

	// Make the form submit button work nicely
	form.OnSubmit = func() {
		name := nameEntry.Text
		if name == "" {
			dialog.ShowInformation("Missing name", "Please enter a habit name.", w)
			return
		}
		desc := descEntry.Text
		color := colorSelect.Selected
		if color == "" {
			color = "#4CAF50"
		}

		var err error
		if existing == nil {
			_, err = store.CreateHabit(name, desc, color)
		} else {
			err = store.UpdateHabit(existing.ID, name, desc, color)
		}
		if err != nil {
			dialog.ShowError(err, w)
			return
		}
		d.Hide()
		onSave()
	}
}
