package main

import (
	"log"
	"os"
	"path/filepath"

	"habit-tracker/db"
	"habit-tracker/ui"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/theme"
)

func main() {
	a := app.NewWithID("com.habittracker.app")
	a.Settings().SetTheme(theme.DarkTheme())

	w := a.NewWindow("Habit Tracker")
	w.Resize(fyne.NewSize(400, 700))
	w.SetFixedSize(false)

	// Determine a writable database path
	dbPath := getDBPath(a)

	store, err := db.Open(dbPath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer store.Close()

	home := ui.NewHome(store, w)
	w.SetContent(home.Content())
	w.ShowAndRun()
}

func getDBPath(a fyne.App) string {
	// Prefer Fyne storage root (works correctly on Android)
	uri := a.Storage().RootURI()
	if uri != nil {
		p := uri.Path()
		if p != "" {
			return filepath.Join(p, "habits.db")
		}
	}

	// Fallback for desktop / when storage is unavailable
	home, err := os.UserHomeDir()
	if err != nil {
		return "habits.db"
	}
	dir := filepath.Join(home, ".habit-tracker")
	_ = os.MkdirAll(dir, 0755)
	return filepath.Join(dir, "habits.db")
}
