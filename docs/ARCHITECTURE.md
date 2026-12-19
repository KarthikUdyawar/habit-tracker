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
- Toggling off deletes the log row. `completed` is always 1 in practice.
- `value` and `note` columns exist but nothing writes them.
- `ON DELETE CASCADE` is declared, but `PRAGMA foreign_keys` is not enabled, so cascade does not run.
- No migration versioning. `migrate` is `CREATE ... IF NOT EXISTS` only.

## Database path

- `main.getDBPath`: uses Fyne `Storage().RootURI()` path if set, else `~/.habit-tracker/habits.db`.
- README says `~/.habit-tracker/habits.db` on desktop. Unverified which branch runs on desktop.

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
