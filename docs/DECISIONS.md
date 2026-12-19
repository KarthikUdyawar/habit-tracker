# Decisions — Habit Tracker

Lightweight ADRs (Architecture Decision Records). Each entry records the context, the decision, the alternatives considered, and the consequences. Entries are never deleted. If a decision changes, the old entry is marked **Superseded** and points to its replacement.

Dates are recorded as the sprint and commit where the decision landed, because the project was built in sprints.

Format:

- **Status**: Accepted, or Superseded by ADR-nnn
- **Date**: sprint and commit
- **Context**, **Decision**, **Alternatives**, **Consequences**

---

## ADR-001: Local-first, offline, single user

- **Status**: Accepted
- **Date**: initial commit (`afc7865`)
- **Context**: A personal habit tracker. Privacy and simplicity matter more than sync.
- **Decision**: All data stays on the device. No accounts, no network, no cloud sync.
- **Alternatives**: Cloud backend with accounts; sync between devices.
- **Consequences**: No login code, no server to run or secure. Data loss is possible if the device is lost, so backup is on the roadmap. Multi-device use is not supported.

## ADR-002: Go with Fyne for the UI

- **Status**: Accepted
- **Date**: initial commit (`afc7865`)
- **Context**: One codebase for desktop and Android, in Go.
- **Decision**: Fyne v2 for the UI.
- **Alternatives**: Flutter; a web app in a wrapper; native Kotlin/Swift.
- **Consequences**: Single language and build. Fyne is still young, so some features need workarounds (see ADR-013). Fyne requires CGO for graphics, so a C compiler is needed to build.

## ADR-003: SQLite through a pure-Go driver

- **Status**: Accepted
- **Date**: initial commit (`afc7865`)
- **Context**: A single-file database with no server.
- **Decision**: SQLite via `modernc.org/sqlite`, which is pure Go with no CGO for the database layer.
- **Alternatives**: `mattn/go-sqlite3` (needs CGO); JSON files; a key-value store.
- **Consequences**: Standard `database/sql` API, real SQL, transactions, and constraints. The database layer compiles without a C compiler. The UI still needs one for Fyne.

## ADR-004: One database connection, WAL mode, busy timeout

- **Status**: Accepted
- **Date**: initial commit (`afc7865`)
- **Context**: SQLite allows one writer at a time. The app is single-user.
- **Decision**: `SetMaxOpenConns(1)`, `journal_mode(WAL)`, and `busy_timeout(5000)` in the DSN.
- **Alternatives**: A larger connection pool.
- **Consequences**: No "database is locked" errors from the app's own connections. Queries queue behind each other, which is fine at this size. Revisit if a background job is ever added.

## ADR-005: Foreign keys enforced in the connection string

- **Status**: Accepted
- **Date**: sprint X1, commit `fe57d38` (test first in `853b035`)
- **Context**: `ON DELETE CASCADE` was declared in the schema but did nothing. SQLite leaves foreign keys off by default, and the setting is per connection.
- **Decision**: `_pragma=foreign_keys(1)` in the DSN, so every connection has it on. Covered by `TestDeleteHabitRemovesItsLogs`.
- **Alternatives**: Delete logs manually in `DeleteHabit`.
- **Consequences**: Deleting a habit removes its logs automatically. Do not remove the pragma. Any new table with a foreign key relies on it.

## ADR-006: No migration system yet

- **Status**: Accepted (revisit before the next schema change)
- **Date**: initial commit (`afc7865`)
- **Context**: The schema has been stable since the start. Only `CREATE TABLE IF NOT EXISTS` runs at startup.
- **Decision**: No version tracking. Schema changes are rare and handled by hand.
- **Alternatives**: A versioned migration tool now.
- **Consequences**: Simple, but the first real schema change needs a migration step added first. This is item 3 in `docs/ROADMAP.md`.

## ADR-007: Untoggling keeps the log row

- **Status**: Accepted; replaces the original delete-on-untoggle behaviour
- **Date**: sprint X1, commit `fe57d38` (test first in `853b035`)
- **Context**: Untoggling deleted the row. That lost any `value` or `note` already saved for that day, and `completed` was always 1, so the column meant nothing.
- **Decision**: `ToggleToday` is an upsert that flips `completed` between 0 and 1. The row stays.
- **Alternatives**: Keep deleting and drop the `completed` column (needs a migration, see ADR-006).
- **Consequences**: Values and notes survive a toggle off and on. All queries that count completions filter on `completed = 1`. Rows with `completed = 0` exist in the database.

## ADR-008: Streaks and rates are computed in Go, not SQL

- **Status**: Accepted
- **Date**: initial commit (`afc7865`); completion rate in sprint X3
- **Context**: Streak rules are easier to read as Go code than as SQL window functions. Today's streak can start from yesterday, which is awkward in SQL.
- **Decision**: `GetStreak` loads completed dates and walks them in Go. `CompletionRate` uses one SQL count and divides in Go.
- **Alternatives**: Window functions for streaks.
- **Consequences**: The rules are easy to read and test. Streaks load all dates for a habit, which is fine for years of daily data.

## ADR-009: Completion rate counts calendar days, missing days are missed

- **Status**: Accepted
- **Date**: sprint X3, commit `51d3df7`
- **Context**: The Analyse tab needed a single percentage per habit.
- **Decision**: Completed days in the last N calendar days (today included), divided by N. Days with no log count as missed. Default N is 30.
- **Alternatives**: Divide by days since the habit was created; divide by days with any log.
- **Consequences**: A habit created 3 days ago still shows a rate over 30 days, which can look low. A future-dated log would count, but the app never creates one.

## ADR-010: Archive is a flag, shown on its own tab

- **Status**: Accepted; replaces ADR-011
- **Date**: sprint X3, commit `51d3df7`
- **Context**: The user wanted archived habits out of the main list.
- **Decision**: `archived` is a column. `ListWithStats` returns active habits, and `ListArchivedWithStats` returns archived ones. The Archive tab has unarchive. Nothing is deleted.
- **Alternatives**: Hard delete (no way back); a separate archive table.
- **Consequences**: Archiving is reversible. Data is kept forever unless `DeleteHabit` is used. The Delete button is not in the UI yet (ROADMAP item 1).

## ADR-011: Archived habits stay in the main list, flagged (superseded)

- **Status**: Superseded by ADR-010
- **Date**: sprint X2, commit `6372e63`
- **Context**: First attempt at archive: keep the habit in the main list with an "(archived)" label, a disabled toggle, and an undo icon.
- **Decision (historical)**: Show archived habits inline.
- **Consequences**: Worked, but cluttered the main list. Replaced by ADR-010.

## ADR-012: Colours stored as hex, shown by name

- **Status**: Accepted
- **Date**: initial commit (hex); sprint X2, commit `7b44ed4` (names)
- **Context**: Users pick colours by name. The database should store a stable, unambiguous value.
- **Decision**: The palette in `ui/colors.go` maps names to hex. The database stores hex. Unknown hex values show as Green in the form.
- **Alternatives**: Store names in the database; store arbitrary colour pickers.
- **Consequences**: Renaming a colour in the palette does not change stored data, only what the dropdown shows. A habit with a colour outside the palette is changed to Green if the user saves it through the form.

## ADR-013: Value and note entered in a dialog, not on the card

- **Status**: Accepted; replaces inline fields on the card
- **Date**: sprint X2, commits `0a4a757` (hide when not applicable) and `6372e63` (dialog)
- **Context**: Text fields inside the scrolling card list blocked the mouse wheel. The root cause is not confirmed (see `docs/TODO.md`).
- **Decision**: A "Log details" button opens a modal dialog with Value and Note. The button is shown only when the habit is done today and not archived (`detailsVisible`).
- **Alternatives**: Keep inline fields and debug the scroll behaviour; use a separate screen.
- **Consequences**: Scrolling works over every card. One extra tap to log details. The fix is a workaround, not a root-cause fix.

## ADR-014: Blank names are rejected in two places

- **Status**: Accepted
- **Date**: sprint "data model cleanup", commit `551d3cc`
- **Context**: A blank or whitespace-only name made an empty card.
- **Decision**: `CreateHabit` and `UpdateHabit` trim and reject blanks, so the database layer enforces it. `habitFormInput` does the same in the UI, so the user sees the error before the database call.
- **Consequences**: Two guards that must stay in sync. Both are covered by tests.

## ADR-015: Storage location

- **Status**: Accepted
- **Date**: sprint "data model cleanup", commit `551d3cc`
- **Context**: The first build used Fyne's storage root on every platform. The README said `~/.habit-tracker` on desktop. The two disagreed.
- **Decision**: `resolveDBPath` uses Fyne's storage root on Android and `~/.habit-tracker/habits.db` everywhere else. A pure function, tested in `main_path_test.go`.
- **Alternatives**: Keep one location for all platforms; make it a setting.
- **Consequences**: Desktop data from the earlier build is not moved automatically. Android is still unverified on a real device for the storage root.

## ADR-016: Export is CSV, one row per log, every habit included

- **Status**: Accepted
- **Date**: sprint X3, commit `51d3df7`
- **Context**: The user wanted all data in one file, with no habit left out.
- **Decision**: A `LEFT JOIN` from habits to logs. Habits with no logs get one row with empty date and log fields. Columns: `habit_id, habit_name, habit_description, habit_color, habit_archived, date, completed, value, note`.
- **Alternatives**: Export the raw `.db` file; one file per table; JSON.
- **Consequences**: CSV opens in any spreadsheet. Column order is part of the file format, so new columns may only be added at the end (see `docs/EXTENDING.md`).

## ADR-017: Pure helper functions for logic, thin widget code

- **Status**: Accepted
- **Date**: sprint X2 onward
- **Context**: The UI has no automated tests. Widget code is hard to test without a display.
- **Decision**: Put decisions in small pure functions (`parseValue`, `habitFormInput`, `detailsVisible`, `formatPercent`, `resolveDBPath`, `hexForColor`). Test those. Keep the widget code as thin as possible. Check the rest by hand with `docs/MANUAL_TESTS.md`.
- **Alternatives**: UI automation (Fyne test driver); no tests for the UI.
- **Consequences**: Logic bugs are caught automatically. Layout and interaction bugs need a manual run.

## ADR-018: Test first for the data layer

- **Status**: Accepted
- **Date**: sprint X1 onward
- **Context**: The project's rules (`docs/CLAUDE.md`) require a failing test before each fix.
- **Decision**: Every DB behaviour starts as a failing test, confirmed red, then the fix turns it green. Records of red and green output are in the sprint history.
- **Consequences**: Slower to start, but each rule the app promises has a test. The git history keeps the red step in separate commits for the first sprint only.

## ADR-019: Trim the DevSecOps prompt to the app's needs

- **Status**: Accepted
- **Date**: documentation sprint, before `afc7865`
- **Context**: The reference prompt describes CI, Docker, ARTEX penetration testing, and much more. This is a small local app with no server.
- **Decision**: No GitHub Actions, Docker, or ARTEX for now. Keep `docs/`, `CLAUDE.md`, pre-commit-style checks through `make check`, and the basic repo files (`LICENSE`, `SECURITY.md`, `CONTRIBUTING.md`, `.gitignore`).
- **Alternatives**: Full pipeline now.
- **Consequences**: Less to maintain. Checks run only when someone runs `make check`. Add CI when the project has contributors or a release process that needs it.

## ADR-020: Markdown checked by Prettier via npx

- **Status**: Accepted
- **Date**: sprint "data model cleanup" (`make md-check`), commit `551d3cc`
- **Context**: Docs need consistent formatting. The project should not gain a Node dependency.
- **Decision**: `make md-check` and `make md-fix` run Prettier through `npx --yes`, so nothing is installed into the project.
- **Consequences**: Needs Node.js and npm on the machine. Prettier's version floats unless pinned in the command.

## ADR-021: Version by `VERSION` and `BUILD`

- **Status**: Accepted
- **Date**: sprint "APK versioning", commit `bef28f2`
- **Context**: Android only updates an installed app when the build number goes up.
- **Decision**: `make apk VERSION=x.y.z BUILD=n`. `VERSION` is the name users see. `BUILD` must increase for each APK that should install over the last.
- **Consequences**: Forgetting to bump `BUILD` gives "app already installed" or a refused update. Bump it every release.

## ADR-022: Go module path is the GitHub path

- **Status**: Accepted
- **Date**: module rename, commit `f519117`, tag `v1.0.2`
- **Context**: `go install` needs a fetchable module path. `habit-tracker` could not be fetched.
- **Decision**: `module github.com/KarthikUdyawar/habit-tracker`.
- **Alternatives**: Keep the short name for local use only.
- **Consequences**: Installable from anywhere with `go install`. Tags before `v1.0.2` use the old path, so they can't be installed with `go install`.

## ADR-023: MIT licence

- **Status**: Accepted
- **Date**: public-repo files, before `afc7865`
- **Context**: The repo was made public.
- **Decision**: MIT, copyright Karthik.
- **Consequences**: Anyone can use, copy, and change the code, with the licence notice kept. Confirm this is the intended licence before publishing more widely.

## ADR-024: Deferred items

- **Status**: Accepted
- **Date**: sprint X2 onward
- **Context**: Some features were judged too large or unclear for their sprint.
- **Decision**: Deferred to `docs/ROADMAP.md`: charts and heatmaps, a dimmed archived style, accessibility labels, Delete button, data backup, migrations, Android verification, CSV import, reminders.
- **Consequences**: The backlog is visible. Items are not started until they have a test-first plan.

## Diagram: superseded decisions

```mermaid
flowchart LR
  adr011["ADR-011: archived habits in the main list"] -->|superseded by| adr010["ADR-010: archive tab"]
  adr007old["Original: untoggle deletes the row"] -->|replaced by| adr007["ADR-007: untoggle keeps the row"]
```
