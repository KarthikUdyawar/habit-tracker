# CLAUDE.md — Habit Tracker

Agent instructions for this repo. Keep short. Details live in `docs/`.

## Project

Offline Go habit tracker. Fyne UI, SQLite via `modernc.org/sqlite`. Single user, no network.

## Stack

- Go 1.22+.
- Fyne v2. `modernc.org/sqlite` (no CGO for SQLite).

## Layout

```bash
main.go          entry, DB path
db/db.go         store, schema, streaks
models/habit.go  structs
ui/home.go       list and cards
ui/habit_form.go add/edit dialog
docs/            PRD, ROADMAP, ARCHITECTURE, USER_FLOW, UI_DESIGN, TODO
```

## Commands

- Run: `go run .`
- Build: `go build ./...`
- Tests: `go test ./...` (none yet; see `docs/TODO.md` item 1)
- Format: `gofmt -l .` and `go vet ./...`

## Rules

- Smallest change that solves the task. No new abstractions without a second use.
- Test first for any code change once the harness exists. Write the failing test, then the fix.
- Handle errors. No `_ =` on writes that can fail. Show user-facing errors via dialog.
- Use parameterized SQL only.
- Keep DB logic in `db/`. UI calls `Store`, never SQL.
- Name things for what they do. Comments explain why, not what.
- Remove unused fields and functions instead of leaving them.
- Do not change schema without a migration step and a note in `docs/ARCHITECTURE.md`.
- No unrelated refactors. No new dependencies without asking.

## Docs

- `docs/` describes as-built behavior. Update it in the same change as the code.
- Known issues go in `docs/TODO.md`, not in code comments.
- Mark anything unverified as "Unverified".

## Git

- Work on a feature branch. Do not commit or push unless asked.
- Never reset, clean, or force-push without explicit approval.

## Definition of Done

- `gofmt` and `go vet` clean.
- Tests added and passing (once harness exists).
- Affected docs updated.
- Diff reviewed. No unrelated files.

## Diagram: definition of done

```mermaid
flowchart LR
  code["Code change"] --> tests["Tests added and passing"]
  tests --> fmt["gofmt and go vet clean"]
  fmt --> docs["Affected docs updated"]
  docs --> review["Diff reviewed, no unrelated files"]
```
