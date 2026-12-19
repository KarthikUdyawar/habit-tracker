package ui

import (
	"github.com/KarthikUdyawar/habit-tracker/db"
	"github.com/KarthikUdyawar/habit-tracker/models"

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

	colorSelect := widget.NewSelect(colorOptions(), nil)
	colorSelect.SetSelected(defaultColorName)

	title := "Add Habit"
	if existing != nil {
		title = "Edit Habit"
		nameEntry.SetText(existing.Name)
		descEntry.SetText(existing.Description)
		// Colors outside the palette fall back to the default name.
		if name, ok := colorNameForHex(existing.Color); ok {
			colorSelect.SetSelected(name)
		}
	}

	var d dialog.Dialog

	form := &widget.Form{
		Items: []*widget.FormItem{
			{Text: "Name", Widget: nameEntry},
			{Text: "Description", Widget: descEntry},
			{Text: "Color", Widget: colorSelect},
		},
		OnSubmit: func() {
			name, hex, err := habitFormInput(nameEntry.Text, colorSelect.Selected)
			if err != nil {
				dialog.ShowError(err, w)
				return
			}

			if existing == nil {
				_, err = store.CreateHabit(name, descEntry.Text, hex)
			} else {
				err = store.UpdateHabit(existing.ID, name, descEntry.Text, hex)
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
