package ui

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"
	"time"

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
		h.list.Add(h.makeHabitCard(item))
	}
	h.list.Refresh()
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

	checkBtn := widget.NewButton("Toggle Today", func() {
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

	editBtn := widget.NewButtonWithIcon("", theme.DocumentCreateIcon(), func() {
		ShowHabitForm(h.store, h.window, &hs.Habit, h.refresh)
	})

	var archiveBtn *widget.Button
	if hs.Archived {
		archiveBtn = widget.NewButtonWithIcon("", theme.ContentUndoIcon(), func() {
			if err := h.store.UnarchiveHabit(hs.ID); err != nil {
				dialog.ShowError(err, h.window)
				return
			}
			h.refresh()
		})
	} else {
		archiveBtn = widget.NewButtonWithIcon("", theme.DeleteIcon(), func() {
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
	rows = append(rows, stats, status, checkBtn, h.detailsEditor(hs))
	body := container.NewVBox(rows...)

	stripe := canvas.NewRectangle(parseHex(hs.Color))
	stripe.SetMinSize(fyne.NewSize(6, 0))

	return widget.NewCard("", "", container.NewBorder(nil, nil, stripe, nil, body))
}

// detailsEditor shows today's optional value and note. Editing is only
// enabled when the habit is done today and not archived, because a value
// needs an existing log row to attach to.
func (h *Home) detailsEditor(hs models.HabitWithStats) fyne.CanvasObject {
	value, note, err := h.store.GetTodayLog(hs.ID)
	if err != nil {
		return widget.NewLabel("Error loading details: " + err.Error())
	}

	valueEntry := widget.NewEntry()
	valueEntry.SetPlaceHolder("Value (optional, e.g. 5.2)")
	if value != 0 {
		valueEntry.SetText(strconv.FormatFloat(value, 'f', -1, 64))
	}

	noteEntry := widget.NewEntry()
	noteEntry.SetPlaceHolder("Note (optional)")
	noteEntry.SetText(note)

	saveBtn := widget.NewButton("Save details", func() {
		v, err := parseValue(valueEntry.Text)
		if err != nil {
			dialog.ShowError(err, h.window)
			return
		}
		today := time.Now().Format("2006-01-02")
		if err := h.store.SetLogDetails(hs.ID, today, v, strings.TrimSpace(noteEntry.Text)); err != nil {
			dialog.ShowError(err, h.window)
			return
		}
		h.refresh()
	})

	if !hs.DoneToday || hs.Archived {
		valueEntry.Disable()
		noteEntry.Disable()
		saveBtn.Disable()
	}

	return container.NewVBox(valueEntry, noteEntry, saveBtn)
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

// parseHex turns "#RRGGBB" into a color, falling back to the theme primary color.
func parseHex(hex string) color.Color {
	var r, g, b int
	if _, err := fmt.Sscanf(hex, "#%02x%02x%02x", &r, &g, &b); err != nil {
		return theme.PrimaryColor()
	}
	return color.NRGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 255}
}
