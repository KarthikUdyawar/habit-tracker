# How This Code Works — A Go Guide for Beginners

This guide walks through the Habit Tracker code from the outside in. It explains the Go ideas you'll meet, then follows one real action (tapping "Toggle Today") through every layer.

Read it with the code open. Each section names the file to look at.

---

## 1. The big picture

The app has four layers. Each layer only talks to the one below it.

```text
ui/      (screens, buttons, dialogs)      what you see and tap
  │
  ▼
db/      (SQL queries, streak math)       how data is stored and read
  │
  ▼
models/  (plain data structs)              the shape of a habit
```

`main.go` starts everything. It opens the window, opens the database, and hands both to the UI.

The data lives in one SQLite file on your device. The UI never writes SQL. It calls methods on a `Store` object from the `db` package, and the `Store` runs the SQL.

---

## 2. Go basics you need first

### Files, packages, and imports

Every `.go` file starts with a `package` line. All files in one folder share that package name.

```go
package db
```

To use code from another package, you `import` it. Standard library packages have short names. Your own packages use the full module path from `go.mod`.

```go
import (
 "database/sql"                                  // standard library
 "fyne.io/fyne/v2"                               // third-party library
 "github.com/KarthikUdyawar/habit-tracker/models" // your own package
)
```

### Exported vs. private names

A name that starts with a capital letter is **exported**, meaning other packages can use it. A lowercase name is private to its package.

- `Open`, `CreateHabit`, `ToggleToday` → exported (used by `ui`)
- `migrate`, `statsFor`, `requireOneRow` → private (used only inside `db`)

This is how Go enforces boundaries. The UI cannot call `migrate`.

### Variables and `:=`

```go
name := "Read"        // declare and set (type inferred: string)
var count int         // declare with zero value (0)
count = 5             // assign to an existing variable
```

`:=` means "declare a new variable here". Use `=` to change one that already exists.

### Structs: grouping data

A struct groups related fields, like a record.

```go
type Habit struct {
 ID          int64
 Name        string
 Description string
 Color       string
 CreatedAt   time.Time
 Archived    bool
}
```

Create one with a literal, and read fields with a dot:

```go
h := models.Habit{Name: "Read", Color: "#4CAF50"}
fmt.Println(h.Name) // Read
```

### Methods: functions attached to a type

A function with a receiver in front belongs to a type. The receiver `(s *Store)` is like `this` or `self` in other languages.

```go
func (s *Store) Close() error {
 return s.db.Close()
}
```

You call it on a value: `store.Close()`.

### Pointers: `*` and `&`

A pointer is the address of a value. `&` takes an address. `*` is the type "pointer to".

```go
func (s *Store) Close() error   // s is a pointer to a Store
store, err := db.Open(path)     // store is *db.Store (a pointer)
ShowHabitForm(store, w, &hs.Habit, h.refresh) // &hs.Habit: address of the Habit inside hs
```

Why pointers here? Two reasons. A `Store` holds an open database connection, so every method must share one `Store`, not copies. And `ShowHabitForm` uses `nil` to mean "new habit" and a pointer to mean "edit this one".

### Multiple return values and errors

Go functions often return a result and an error:

```go
store, err := db.Open(dbPath)
if err != nil {
 log.Fatalf("open database: %v", err)
}
```

This `if err != nil` pattern appears everywhere. It's how Go handles failure. There are no exceptions. Every function that can fail says so in its return type, and you check it.

The `_` (blank identifier) means "I don't need this value":

```go
id, _ := res.LastInsertId()   // ignore the error
```

This code avoids `_` for errors, because ignoring an error hides bugs. The one exception is `_ "modernc.org/sqlite"` in `db.go`, which means "import this package only for its side effect": it registers the SQLite driver.

### `defer`: run this when the function ends

`defer` schedules a call to run when the surrounding function returns, even on an error path.

```go
rows, err := s.db.Query(...)
if err != nil {
 return nil, err
}
defer rows.Close() // runs when the function exits, however it exits
```

You'll see it for `Close` calls and for `Store.Close` in `main.go`.

### Slices: lists

```go
var habits []models.Habit          // nil slice, empty
habits = append(habits, h)         // add an item
for i, h := range habits { ... }   // loop with index and item
for _, h := range habits { ... }   // loop with item only (_ skips the index)
```

### Interfaces: "anything that can do this"

An interface lists methods. Any type with those methods satisfies it, with no declaration needed.

`io.Writer` has one method, `Write`. `ExportCSV` takes an `io.Writer`, so it works with a file, a buffer, or a test buffer, without changes.

```go
func (s *Store) ExportCSV(w io.Writer) error
```

`fyne.CanvasObject` is also an interface. Every widget (label, button, card) satisfies it, so one container can hold any mix of them.

### Closures: functions passed as values

A function can be stored in a variable or passed as an argument. A function literal that uses variables from its surroundings is a **closure**.

```go
checkBtn := newPointerButton("Toggle Today", func() {
 h.store.ToggleToday(hs.ID) // uses hs and h from the surrounding code
 h.refresh()
})
```

Button callbacks are closures. They remember `hs` (which habit this card shows) when the user taps later.

### Constants and the `iota`-free palette

```go
const defaultColorName = "Green"
```

Constants can't change. The palette in `ui/colors.go` is a `var` (a slice of structs), so it's built once and read many times.

---

## 3. `main.go`: where the program starts

```go
func main() {
 a := app.NewWithID("com.habittracker.app")
 a.Settings().SetTheme(theme.DarkTheme())

 w := a.NewWindow("Habit Tracker")
 w.Resize(fyne.NewSize(400, 700))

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
```

Step by step:

1. `app.NewWithID` creates the Fyne application. The ID identifies the app to the OS.
2. The dark theme is set.
3. A window is created and sized.
4. `getDBPath` picks where the database file goes.
5. `db.Open` opens the database, creates tables if needed, and returns a `Store`.
6. `log.Fatalf` stops the program with a message if the database can't open.
7. `defer store.Close()` closes the database when `main` returns.
8. `ui.NewHome` builds the screens. `SetContent` puts them in the window.
9. `ShowAndRun` starts the event loop. It blocks here until the window closes.

### Path choice

```go
func resolveDBPath(goos, androidRoot, home string) string
```

This is a pure function: same inputs, same output, no side effects. That's why it's easy to test. On Android it uses Fyne's storage folder. Everywhere else it uses `~/.habit-tracker/habits.db`. `main_path_test.go` checks each case.

---

## 4. `models/habit.go`: the data shapes

```go
type Habit struct { ... }             // one habit, as stored
type HabitWithStats struct {
 Habit                             // embedded: all Habit fields are promoted
 CurrentStreak int
 BestStreak    int
 TotalDone     int
 DoneToday     bool
}
```

`HabitWithStats` embeds `Habit`. That means `hs.Name` works directly, even though `Name` lives in the embedded `Habit`. It's a convenient way to bundle a habit with its numbers.

This file has no logic, only shapes. That's intentional.

---

## 5. `db/db.go`: storing and reading data

### The Store

```go
type Store struct {
 db *sql.DB
}
```

`sql.DB` from the standard library is a connection pool. `Store` wraps it so the rest of the app never writes SQL directly.

### Opening the database

`Open` does four things:

1. Creates the folder if it doesn't exist (`os.MkdirAll`).
2. Builds a connection string (DSN) with three settings:
   - `busy_timeout(5000)`: wait up to 5 seconds if the file is locked.
   - `journal_mode(WAL)`: a faster, safer write mode.
   - `foreign_keys(1)`: turn on foreign-key checks. Without this, `ON DELETE CASCADE` does nothing.
3. Limits the pool to one connection with `SetMaxOpenConns(1)`. SQLite handles one writer at a time, so one connection avoids conflicts.
4. Runs `migrate`, which creates the tables.

### Migrate

`migrate` runs `CREATE TABLE IF NOT EXISTS`. Running it twice does nothing the second time. That's why the first test reopens the database and checks it still works.

There's no version tracking yet. Before changing the schema, add a migration system (see `docs/ROADMAP.md`).

### The two tables

```text
habits        id, name, description, color, created_at, archived
habit_logs    id, habit_id, date, completed, value, note, created_at
              UNIQUE(habit_id, date)   → one log per habit per day
```

A row in `habit_logs` is one day for one habit. `completed` is 1 when done, 0 when undone. The row stays after undoing, so `value` and `note` survive.

### Writing: the pattern

Most methods follow one pattern:

```go
func (s *Store) ArchiveHabit(id int64) error {
 res, err := s.db.Exec(`UPDATE habits SET archived = 1 WHERE id = ?`, id)
 if err != nil {
  return err
 }
 return requireOneRow(res, id)
}
```

- `Exec` runs SQL that changes data and returns a result.
- The `?` placeholders are filled by the extra arguments. This prevents SQL injection. Never build SQL with string concatenation.
- `requireOneRow` checks that a row was actually changed. If the ID didn't exist, it returns an error. Without this, archiving a missing habit would quietly do nothing.

### Reading: the pattern

```go
rows, err := s.db.Query(query)
if err != nil { return nil, err }
defer rows.Close()
for rows.Next() {
 var h models.Habit
 rows.Scan(&h.ID, &h.Name, ...)   // copy columns into fields
 habits = append(habits, h)
}
if err := rows.Err(); err != nil { return nil, err }
```

`Scan` copies each column into a variable. You pass addresses (`&h.ID`) so `Scan` can write into them. `rows.Err()` catches errors that happen mid-loop.

### Toggle today: the upsert

```go
err := s.db.QueryRow(
 `INSERT INTO habit_logs (...) VALUES (?, ?, 1, 0, '', ?)
  ON CONFLICT(habit_id, date) DO UPDATE SET completed = 1 - habit_logs.completed
  RETURNING completed`,
 ...
).Scan(&completed)
```

This one statement does two jobs:

- If no row exists for today, it inserts one with `completed = 1`.
- If a row exists, it flips `completed` between 0 and 1.

`1 - x` is the flip trick: 1 − 1 = 0, and 1 − 0 = 1. `RETURNING` gives back the new value, so the function can report the new state.

### Streaks: plain Go logic

`GetStreak` loads all completed dates, newest first, and works through them in Go:

- **Current streak**: counts back from today. If today isn't done yet, yesterday can start the streak, so the streak doesn't reset each morning.
- **Best streak**: scans the sorted dates and tracks the longest run of consecutive days.

Dates are stored as text (`2006-01-02`) and parsed with `time.Parse`.

Go's date format is unusual: you don't write `YYYY-MM-DD`. You write the reference date, `2006-01-02`, in the layout you want. This is the most surprising Go rule for newcomers.

### Completion rate

`CompletionRate(habitID, days)` counts completed logs in the last N days and divides by N. Days with no log count as missed, because they're not in the count.

### CSV export

`ExportCSV(w io.Writer)` writes to whatever you pass in. It uses `encoding/csv` and a `LEFT JOIN`, so every habit appears, including habits with no logs.

```go
cw := csv.NewWriter(w)
cw.Write(header)
for rows.Next() { cw.Write(record) }
cw.Flush()
```

`Flush` pushes buffered output to the writer. Forgetting it loses the last rows.

---

## 6. `ui/`: the screens

Fyne builds the interface out of **widgets** and **containers**.

- Widgets: `widget.NewLabel`, `widget.NewButton`, `widget.NewEntry`.
- Containers: `container.NewVBox` (stacks top to bottom), `container.NewBorder` (edges and a center), `container.NewVScroll` (scrollable).

### `home.go`: the tabs and cards

```go
type Home struct {
 store       *db.Store
 window      fyne.Window
 activeList  *fyne.Container
 archiveList *fyne.Container
 analyseList *fyne.Container
}
```

`Home` keeps references to the three lists so `refresh()` can rebuild them.

**`Content()`** builds the layout once: three tabs, each with a header and a scrolling list.

**`refresh()`** is the core update function. It reloads data and rebuilds each list:

```go
func (h *Home) refresh() {
 active, activeErr := h.store.ListWithStats()
 archived, archivedErr := h.store.ListArchivedWithStats()
 fillList(h.activeList, active, activeErr, "...", h.makeHabitCard)
 ...
}
```

Every action calls `refresh()` after changing data. That's simple and correct, and fine at this size. The trade-off is that the whole list rebuilds each time.

**`fillList`** takes the list, the data, an error, empty-state text, and a function that makes one card. Passing `h.makeHabitCard` as an argument is a **method value**: the function is passed without being called.

**`makeHabitCard`** builds one card from a `HabitWithStats`. It creates labels and buttons, decides which are enabled, and returns a `widget.NewCard`. Each button's callback is a closure over `hs`, so tapping it acts on the right habit.

### `habit_form.go`: the add/edit dialog

```go
func ShowHabitForm(store *db.Store, w fyne.Window, existing *models.Habit, onSave func())
```

- `existing == nil` means add. Otherwise, edit.
- `onSave` is the callback to run after a successful save. It's passed in as `h.refresh`.
- `var d dialog.Dialog` is declared before the form, because the submit handler needs to close the dialog that is created after it. This is a common Go pattern for self-referencing callbacks.

On submit, the form calls `habitFormInput`, a pure function that trims the name, rejects blanks, and maps the color name to hex. Then it calls `CreateHabit` or `UpdateHabit`.

### `details.go`: the "Log details" dialog

`detailsVisible(hs)` is a one-line rule: show the button only when done today and not archived. It's pure, so it's tested.

`showDetailsDialog` opens a form for today's value and note. The fields live in a dialog, not on the card, because text fields inside the scrolling list blocked the mouse wheel. That's a UI workaround; see `docs/TODO.md`.

`parseValue` turns the text into a number. Blank becomes 0, and bad input returns an error. It's pure, so it's tested.

### `analyse.go`: the Analyse tab

`formatPercent(0.07)` returns `"7%"`. Pure, so it's tested.

`fillAnalyse` calls `CompletionRate` and `hs.CurrentStreak` for each habit and builds a card.

### `export.go`: the CSV save dialog

`dialog.NewFileSave` opens the OS save dialog. Its callback gets a writer (`wc`), which is passed straight to `store.ExportCSV`. This is the place where the `io.Writer` interface pays off: the DB code doesn't know it's writing to a file.

`defer wc.Close()` closes the file when the callback returns.

### `colors.go`: the palette

```go
var palette = []struct {
 name string
 hex  string
}{ ... }
```

An anonymous struct in a slice. The dropdown shows `name`; the database stores `hex`. `hexForColor` and `colorNameForHex` translate between them.

### `buttons.go`: the pointer cursor

```go
type pointerButton struct {
 *widget.Button
}
```

This is **embedding**: `pointerButton` gets every method of `*widget.Button` automatically. It then overrides only `Cursor()` to return the hand cursor. Everything else (tapping, text, disabling) works as before.

`ExtendBaseWidget` is a Fyne requirement for custom widgets. Copy it as-is.

### `Fyne` and goroutines

You won't see `go someFunction()` in this project. Fyne runs all UI code on one thread, through an event loop. Button callbacks run on that thread, so no locks are needed. Database calls are fast, so they run on the UI thread too. If a query ever got slow, you'd move it to a goroutine.

---

## 7. Tracing one tap: "Toggle Today"

Here's everything that happens when you tap a habit's Toggle button:

1. Fyne sends the tap to the `widget.Button`.
2. The button runs its callback, a closure from `makeHabitCard`.
3. The callback calls `h.store.ToggleToday(hs.ID)`.
4. `ToggleToday` runs the upsert SQL, flipping `completed` for today.
5. It returns the new state and an error. If there's an error, `dialog.ShowError` shows it, and the function returns early.
6. On success, `h.refresh()` runs.
7. `refresh` calls `ListWithStats`, which for each habit calls `GetStreak` and `IsDoneToday`.
8. `fillList` clears each list and adds new cards.
9. Fyne redraws the window.

Steps 4 through 7 are the "data" half. Steps 1 through 3 and 8 through 9 are the "UI" half. Every feature follows this shape.

---

## 8. Tests

Go tests live in files ending in `_test.go`, in the same folder as the code.

```go
func TestOpenCreatesSchemaAndIsIdempotent(t *testing.T) {
 store, err := Open(filepath.Join(t.TempDir(), "habits.db"))
 if err != nil {
  t.Fatalf("Open: %v", err)
 }
 ...
}
```

- Every test function starts with `Test` and takes `*testing.T`.
- `t.Fatalf` stops the test at once. `t.Errorf` records a failure and continues.
- `t.TempDir()` gives a folder that is deleted after the test. Each test gets a fresh database.
- Table-driven tests put many cases in a slice and loop over them. `TestParseValue` and `TestFormatPercent` do this.
- `t.Run` creates named sub-tests, so failures are easy to find.

Run them:

```bash
make test              # all tests
make test-verbose      # every test name and result
go test ./db -run TestDeleteHabit -v   # one test
```

The UI widgets aren't unit-tested. That's why the design moves logic into pure functions, which are tested, and keeps the widget code thin.

---

## 9. Tools you'll use

| Command          | What it does                                            |
| ---------------- | ------------------------------------------------------- |
| `go run .`       | Compile and run the app.                                |
| `go build ./...` | Check that everything compiles.                         |
| `go test ./...`  | Run all tests.                                          |
| `go vet ./...`   | Catch common mistakes the compiler allows.              |
| `gofmt -w .`     | Format Go code in the standard style.                   |
| `go mod tidy`    | Add missing and remove unused dependencies in `go.mod`. |
| `make check`     | All of the above, plus Markdown checks.                 |

`go.mod` lists the module name and dependencies. `go.sum` records exact checksums, so builds are reproducible. Don't edit `go.sum` by hand.

---

## 10. Try these to learn

Do these on a branch, so you can throw them away.

1. **Change a label.** In `ui/home.go`, change `"No habits yet."` and run `make run`. Small change, visible result.
2. **Add a test.** In `ui/analyse_test.go`, add a case to `TestFormatPercent` for `0.333`. Run `make test`. It should expect `"33%"`.
3. **Break a test on purpose.** Change `want` in one case to a wrong value, run `make test`, read the failure message, then fix it.
4. **Follow the data.** Put `fmt.Println("refresh")` at the top of `refresh()` and tap buttons. You'll see when the UI reloads.
5. **Read `db/db_test.go` top to bottom.** Each test describes one rule the app promises. Those tests are the most accurate description of behavior.

---

## 11. Glossary

| Term           | Meaning                                                         |
| -------------- | --------------------------------------------------------------- |
| Package        | A folder of Go files sharing a name.                            |
| Module         | The whole project, defined by `go.mod`.                         |
| Exported       | Capitalised name, usable from other packages.                   |
| Struct         | A group of named fields.                                        |
| Method         | A function with a receiver, like `func (s *Store) Close()`.     |
| Pointer (`*T`) | The address of a value of type `T`.                             |
| `&x`           | The address of `x`.                                             |
| `nil`          | No value: nil pointer, nil slice, nil error.                    |
| Error          | A value returned as the last result. `nil` means success.       |
| `defer`        | Run this call when the function returns.                        |
| Slice          | A growable list.                                                |
| Interface      | A set of methods any type can satisfy.                          |
| Closure        | A function that remembers variables from where it was written.  |
| Goroutine      | A lightweight thread. Not used here.                            |
| Embedding      | A struct that includes another, gaining its fields and methods. |
| `_`            | Blank identifier: discard a value.                              |
| Test table     | A slice of cases looped over by one test.                       |

## Diagram: one tap, end to end

```mermaid
sequenceDiagram
  participant U as User
  participant B as Toggle button
  participant H as Home
  participant S as Store
  participant D as SQLite
  U->>B: tap
  B->>S: ToggleToday
  S->>D: INSERT ... ON CONFLICT ... RETURNING
  D-->>S: completed 0 or 1
  S-->>B: done, error
  B->>H: refresh
  H->>S: ListWithStats
  S->>D: queries for each habit
  D-->>S: rows
  S-->>H: habits with stats
  H-->>U: cards redrawn
```
