# Architecture — Habit Tracker

Status: as-built.

## Stack

- Go. UI: Fyne v2. Storage: SQLite via `modernc.org/sqlite` (pure Go, no CGO in the SQLite layer).

## Packages

| Path               | Role                                                  |
| ------------------ | ----------------------------------------------------- |
| `main.go`          | Entry. Opens window, resolves DB path, opens store.   |
| `db/db.go`         | `Store`: schema, CRUD, toggle, streak math.           |
| `models/habit.go`  | Plain structs: `Habit`, `HabitLog`, `HabitWithStats`. |
| `ui/home.go`       | Main list and habit cards.                            |
| `ui/habit_form.go` | Add/Edit dialog.                                      |

Dependency direction: `main` → `ui` → `db` → `models`. `models` imports nothing internal.

## Data flow

1. `main` resolves DB path, calls `db.Open`.
2. `db.Open` creates the directory, opens SQLite with WAL and a 5s busy timeout, sets max open conns to 1, runs `migrate`.
3. `ui.NewHome` calls `ListWithStats`, which runs per-habit queries for streaks and today's status.
4. User actions call `Store` methods directly, then `refresh()` re-queries everything.

No caching. Every refresh rebuilds the list from SQLite.

## Database

```sql
habits (id, name, description, color, created_at, archived)
habit_logs (id, habit_id, date, completed, value, note, created_at, UNIQUE(habit_id, date))
```

- `date` is local `YYYY-MM-DD`.
- `created_at` is UTC RFC3339.
- Toggling off sets `completed = 0`; the row is kept.
- `value` and `note` are set through `SetLogDetails` from a "Log details" dialog, shown only for habits done today and not archived. The dialog exists because text fields in the scrolling list blocked the mouse wheel.
- `ON DELETE CASCADE` is enforced (`foreign_keys(1)` is set in the DSN).
- No migration versioning. `migrate` is `CREATE ... IF NOT EXISTS` only.

## Database path

- `main.resolveDBPath`: Fyne storage root on Android; `~/.habit-tracker/habits.db` on every other platform.
- Desktop location matches the README. Earlier builds used the Fyne storage path on desktop; existing data there is not migrated.

## Streaks

- Computed in Go from all completed dates, newest first.
- Current streak counts back from today; yesterday is allowed if today is not yet done.
- Best streak is longest run of consecutive dates.

## Security notes

- SQL uses parameterized queries.
- No network. No auth (single local user).
- DB file is unencrypted and sits in app storage.

## Trade-offs

- N+1 queries in `ListWithStats`. Fine for tens of habits.
- Single connection. Simple, avoids write contention.

## Archive, analytics, and export (sprint X3)

- `ListWithStats` returns active habits. `ListArchivedWithStats` returns archived ones. Both use `statsFor`.
- `CompletionRate(habitID, days)`: completed days in the last `days` calendar days (today included), divided by `days`. Days with no log count as not done.
- `ExportCSV(io.Writer)`: LEFT JOIN of habits to logs, so every habit appears. One row per log. A habit with no logs gets one row with empty log fields. Header: `habit_id, habit_name, habit_description, habit_color, habit_archived, date, completed, value, note`.
- The Analyse tab and CSV export live in `ui/analyse.go` and `ui/export.go`.
- Unverified: the Fyne save dialog on Android.

The full file-by-file map is in `docs/EXTENDING.md`.

## Diagram: layers

```mermaid
flowchart TD
  main["main.go: start, choose DB path"] --> ui["ui: screens, dialogs, export"]
  main --> db["db: SQL, streaks, CSV"]
  ui --> db
  db --> models["models: data shapes"]
  ui --> models
  db --> file[("habits.db (SQLite file)")]
```

## Diagram: tables

```mermaid
erDiagram
  HABITS ||--o{ HABIT_LOGS : "has one per day"
  HABITS {
    integer id PK
    text name
    text description
    text color
    text created_at
    integer archived
  }
  HABIT_LOGS {
    integer id PK
    integer habit_id FK
    text date
    integer completed
    real value
    text note
    text created_at
  }
```
