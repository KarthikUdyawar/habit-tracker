package main

import (
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/KarthikUdyawar/habit-tracker/db"
	"github.com/KarthikUdyawar/habit-tracker/ui"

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
	root := ""
	if uri := a.Storage().RootURI(); uri != nil {
		root = uri.Path()
	}
	home, _ := os.UserHomeDir()
	return resolveDBPath(runtime.GOOS, root, home)
}

// resolveDBPath picks the database file: Fyne storage on Android, ~/.habit-tracker elsewhere.
func resolveDBPath(goos, androidRoot, home string) string {
	if goos == "android" && androidRoot != "" {
		return filepath.Join(androidRoot, "habits.db")
	}
	if home == "" {
		return "habits.db"
	}
	return filepath.Join(home, ".habit-tracker", "habits.db")
}
