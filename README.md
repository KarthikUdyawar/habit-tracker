# Habit Tracker (Go + Fyne + SQLite)

A local-first, offline habit tracking app written in pure Go.

- **UI**: Fyne (Material-inspired, works on desktop + Android)
- **Database**: SQLite via `modernc.org/sqlite` (pure Go, no CGO)
- **Storage**: App private directory on Android / `~/.habit-tracker` on desktop

## Features

- Create, edit and archive habits
- One-tap toggle for today
- Current streak, best streak and total completions
- Dark theme by default
- Fully offline – no accounts, no cloud

---

## 1. Prerequisites

### Desktop (Linux / macOS / Windows)

- Go 1.22 or newer  
  https://go.dev/dl/
- A C compiler (required by Fyne for graphics):
  - **Ubuntu/Debian**: `sudo apt install gcc libgl1-mesa-dev xorg-dev`
  - **Fedora**: `sudo dnf install gcc libXcursor-devel libXrandr-devel mesa-libGL-devel libXi-devel`
  - **macOS**: `xcode-select --install`
  - **Windows**: Install TDM-GCC or use MSYS2

### Android packaging extra tools

- Android SDK + NDK (easiest via Android Studio)
- Set environment variables:
  ```bash
  export ANDROID_HOME=$HOME/Android/Sdk
  export ANDROID_NDK_HOME=$ANDROID_HOME/ndk/<version>
  ```
- Install the Fyne packaging tool:
  ```bash
  go install fyne.io/tools/cmd/fyne@latest
  ```

---

## 2. Build & Run (Desktop)

```bash
# Clone / unzip the project
cd habit-tracker

# Download dependencies
go mod tidy

# Run
go run .
```

The database file will be created at `~/.habit-tracker/habits.db`.

---

## 3. Package for Android

```bash
# Make sure fyne tool is in PATH
export PATH=$PATH:$(go env GOPATH)/bin

# Build APK (replace icon if you have one)
fyne package -os android -appID com.habittracker.app -name "Habit Tracker"

# The resulting .apk can be installed with:
# adb install Habit\ Tracker.apk
```

### Optional: custom icon

Place a 512×512 PNG named `Icon.png` in the project root, then:

```bash
fyne package -os android -appID com.habittracker.app -name "Habit Tracker" -icon Icon.png
```

---

## 4. Project Layout

```
habit-tracker/
├── main.go              # Entry point + DB path logic
├── go.mod / go.sum
├── db/
│   └── db.go            # SQLite store (CRUD + streaks)
├── models/
│   └── habit.go         # Data structures
├── ui/
│   ├── home.go          # Main list + cards
│   └── habit_form.go    # Add / Edit dialog
└── README.md
```

---

## 5. Database Schema

```sql
habits (
  id, name, description, color, created_at, archived
)

habit_logs (
  id, habit_id, date (YYYY-MM-DD), completed, value, note, created_at
  UNIQUE(habit_id, date)
)
```

---

## 6. Tips

- On Android the DB lives inside the app’s private files directory (safe & sandboxed).
- To reset data on desktop simply delete `~/.habit-tracker/habits.db`.
- You can extend the app with measurable habits (value field already exists in the schema), reminders, or JSON export later.

Enjoy building better habits!
