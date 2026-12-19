package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"

	"github.com/KarthikUdyawar/habit-tracker/db"
)

// showCSVExport asks where to save, then writes every habit and log as CSV.
func showCSVExport(store *db.Store, w fyne.Window) {
	d := dialog.NewFileSave(func(wc fyne.URIWriteCloser, err error) {
		if err != nil {
			dialog.ShowError(err, w)
			return
		}
		if wc == nil {
			return // user cancelled
		}
		defer wc.Close()
		if err := store.ExportCSV(wc); err != nil {
			dialog.ShowError(err, w)
			return
		}
		dialog.ShowInformation("Export complete", "Habits and logs saved as CSV.", w)
	}, w)
	d.SetFileName("habits.csv")
	d.SetFilter(storage.NewExtensionFileFilter([]string{".csv"}))
	d.Show()
}
