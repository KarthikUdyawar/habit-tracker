package ui

import (
	"fmt"
	"image/color"

	"habit-tracker/db"
	"habit-tracker/models"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type Home struct {
	store  *db.Store
	window fyne.Window
	list   *fyne.Container
}

func NewHome(store *db.Store, w fyne.Window) *Home {
	h := &Home{store: store, window: w}
	h.list = container.NewVBox()
	h.refresh()
	return h
}

func (h *Home) Content() fyne.CanvasObject {
	title := canvas.NewText("Habit Tracker", color.White)
	title.TextSize = 24
	title.TextStyle = fyne.TextStyle{Bold: true}

	addBtn := widget.NewButtonWithIcon("Add Habit", theme.ContentAddIcon(), func() {
		ShowHabitForm(h.store, h.window, nil, h.refresh)
	})

	header := container.NewBorder(nil, nil, title, addBtn)

	scroll := container.NewVScroll(h.list)
	scroll.SetMinSize(fyne.NewSize(300, 400))

	return container.NewBorder(
		container.NewPadded(header),
		nil, nil, nil,
		container.NewPadded(scroll),
	)
}

func (h *Home) refresh() {
	h.list.Objects = nil

	items, err := h.store.ListWithStats()
	if err != nil {
		h.list.Add(widget.NewLabel("Error loading habits: " + err.Error()))
		h.list.Refresh()
		return
	}

	if len(items) == 0 {
		empty := widget.NewLabel("No habits yet.\nTap + to add your first habit.")
		empty.Alignment = fyne.TextAlignCenter
		h.list.Add(empty)
		h.list.Refresh()
		return
	}

	for _, item := range items {
		card := h.makeHabitCard(item)
		h.list.Add(card)
	}
	h.list.Refresh()
}

func (h *Home) makeHabitCard(hs models.HabitWithStats) fyne.CanvasObject {
	name := widget.NewLabel(hs.Name)
	name.TextStyle = fyne.TextStyle{Bold: true}

	stats := widget.NewLabel(fmt.Sprintf("🔥 %d day streak  •  Best %d  •  Total %d",
		hs.CurrentStreak, hs.BestStreak, hs.TotalDone))
	stats.TextStyle = fyne.TextStyle{Italic: true}

	var status *widget.Label
	if hs.DoneToday {
		status = widget.NewLabel("✅ Done today")
	} else {
		status = widget.NewLabel("⬜ Not yet")
	}

	checkBtn := widget.NewButton("Toggle Today", func() {
		_, err := h.store.ToggleToday(hs.ID)
		if err != nil {
			dialog.ShowError(err, h.window)
			return
		}
		h.refresh()
	})
	if hs.DoneToday {
		checkBtn.Importance = widget.LowImportance
	} else {
		checkBtn.Importance = widget.HighImportance
	}

	editBtn := widget.NewButtonWithIcon("", theme.DocumentCreateIcon(), func() {
		ShowHabitForm(h.store, h.window, &hs.Habit, h.refresh)
	})

	archiveBtn := widget.NewButtonWithIcon("", theme.DeleteIcon(), func() {
		dialog.ShowConfirm("Archive habit?",
			fmt.Sprintf("Archive \"%s\"?", hs.Name),
			func(ok bool) {
				if ok {
					if err := h.store.ArchiveHabit(hs.ID); err != nil {
						dialog.ShowError(err, h.window)
						return
					}
					h.refresh()
				}
			}, h.window)
	})

	top := container.NewBorder(nil, nil, name, container.NewHBox(editBtn, archiveBtn))
	body := container.NewVBox(top, stats, status, checkBtn)

	card := widget.NewCard("", "", body)
	return card
}
