package ui

import (
	"fmt"
	"image/color"

	"github.com/KarthikUdyawar/habit-tracker/db"
	"github.com/KarthikUdyawar/habit-tracker/models"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type Home struct {
	store       *db.Store
	window      fyne.Window
	activeList  *fyne.Container
	archiveList *fyne.Container
	analyseList *fyne.Container
}

func NewHome(store *db.Store, w fyne.Window) *Home {
	h := &Home{
		store:       store,
		window:      w,
		activeList:  container.NewVBox(),
		archiveList: container.NewVBox(),
		analyseList: container.NewVBox(),
	}
	h.refresh()
	return h
}

// Content builds three tabs: Habits (active), Archive, and Analyse.
func (h *Home) Content() fyne.CanvasObject {
	title := canvas.NewText("Habit Tracker", color.White)
	title.TextSize = 24
	title.TextStyle = fyne.TextStyle{Bold: true}

	addBtn := newPointerButtonWithIcon("Add Habit", theme.ContentAddIcon(), func() {
		ShowHabitForm(h.store, h.window, nil, h.refresh)
	})
	header := container.NewBorder(nil, nil, title, addBtn)

	habitsTab := container.NewBorder(
		container.NewPadded(header),
		nil, nil, nil,
		container.NewPadded(container.NewVScroll(h.activeList)),
	)
	archiveTab := container.NewPadded(container.NewVScroll(h.archiveList))

	exportBtn := newPointerButtonWithIcon("Export CSV", theme.DownloadIcon(), func() {
		showCSVExport(h.store, h.window)
	})
	analyseHeader := container.NewBorder(nil, nil, nil, exportBtn)
	analyseTab := container.NewBorder(
		container.NewPadded(analyseHeader),
		nil, nil, nil,
		container.NewPadded(container.NewVScroll(h.analyseList)),
	)

	return container.NewAppTabs(
		container.NewTabItem("Habits", habitsTab),
		container.NewTabItem("Archive", archiveTab),
		container.NewTabItem("Analyse", analyseTab),
	)
}

func (h *Home) refresh() {
	active, activeErr := h.store.ListWithStats()
	archived, archivedErr := h.store.ListArchivedWithStats()

	fillList(h.activeList, active, activeErr, "No habits yet.\nTap + to add your first habit.", h.makeHabitCard)
	fillList(h.archiveList, archived, archivedErr, "No archived habits.", h.makeHabitCard)
	fillAnalyse(h.analyseList, h.store)
}

func fillList(list *fyne.Container, items []models.HabitWithStats, err error, emptyText string, card func(models.HabitWithStats) fyne.CanvasObject) {
	list.Objects = nil
	switch {
	case err != nil:
		list.Add(widget.NewLabel("Error loading habits: " + err.Error()))
	case len(items) == 0:
		empty := widget.NewLabel(emptyText)
		empty.Alignment = fyne.TextAlignCenter
		list.Add(empty)
	default:
		for _, item := range items {
			list.Add(card(item))
		}
	}
	list.Refresh()
}

func (h *Home) makeHabitCard(hs models.HabitWithStats) fyne.CanvasObject {
	nameText := hs.Name
	if hs.Archived {
		nameText += " (archived)"
	}
	name := widget.NewLabel(nameText)
	name.TextStyle = fyne.TextStyle{Bold: true}

	stats := widget.NewLabel(fmt.Sprintf("🔥 %d day streak  •  Best %d  •  Total %d",
		hs.CurrentStreak, hs.BestStreak, hs.TotalDone))
	stats.TextStyle = fyne.TextStyle{Italic: true}

	var status *widget.Label
	switch {
	case hs.Archived:
		status = widget.NewLabel("🗄 Archived")
	case hs.DoneToday:
		status = widget.NewLabel("✅ Done today")
	default:
		status = widget.NewLabel("⬜ Not yet")
	}

	checkBtn := newPointerButton("Toggle Today", func() {
		if _, err := h.store.ToggleToday(hs.ID); err != nil {
			dialog.ShowError(err, h.window)
			return
		}
		h.refresh()
	})
	switch {
	case hs.Archived:
		checkBtn.Disable()
	case hs.DoneToday:
		checkBtn.Importance = widget.LowImportance
	default:
		checkBtn.Importance = widget.HighImportance
	}

	editBtn := newPointerButtonWithIcon("", theme.DocumentCreateIcon(), func() {
		ShowHabitForm(h.store, h.window, &hs.Habit, h.refresh)
	})

	var archiveBtn *pointerButton
	if hs.Archived {
		archiveBtn = newPointerButtonWithIcon("", theme.ContentUndoIcon(), func() {
			if err := h.store.UnarchiveHabit(hs.ID); err != nil {
				dialog.ShowError(err, h.window)
				return
			}
			h.refresh()
		})
	} else {
		archiveBtn = newPointerButtonWithIcon("", theme.DeleteIcon(), func() {
			dialog.ShowConfirm("Archive habit?",
				fmt.Sprintf("Archive \"%s\"?", hs.Name),
				func(ok bool) {
					if !ok {
						return
					}
					if err := h.store.ArchiveHabit(hs.ID); err != nil {
						dialog.ShowError(err, h.window)
						return
					}
					h.refresh()
				}, h.window)
		})
	}

	top := container.NewBorder(nil, nil, name, container.NewHBox(editBtn, archiveBtn))
	rows := []fyne.CanvasObject{top}
	if hs.Description != "" {
		desc := widget.NewLabel(hs.Description)
		desc.Wrapping = fyne.TextWrapWord
		rows = append(rows, desc)
	}
	rows = append(rows, stats, status, checkBtn)
	if detailsVisible(hs) {
		rows = append(rows, newPointerButton("Log details", func() {
			showDetailsDialog(h.store, h.window, hs, h.refresh)
		}))
	}
	body := container.NewVBox(rows...)

	stripe := canvas.NewRectangle(parseHex(hs.Color))
	stripe.SetMinSize(fyne.NewSize(6, 0))

	return widget.NewCard("", "", container.NewBorder(nil, nil, stripe, nil, body))
}

// parseHex turns "#RRGGBB" into a color, falling back to the theme primary color.
func parseHex(hex string) color.Color {
	var r, g, b int
	if _, err := fmt.Sscanf(hex, "#%02x%02x%02x", &r, &g, &b); err != nil {
		return theme.PrimaryColor()
	}
	return color.NRGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 255}
}
