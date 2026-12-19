# Extending Habit Tracker

Read first: `docs/CLAUDE.md` (rules) and `docs/ARCHITECTURE.md` (how the pieces fit).

## File map

| File               | What lives there                                                     |
| ------------------ | -------------------------------------------------------------------- |
| `main.go`          | Window setup; `resolveDBPath` picks the database location.           |
| `db/db.go`         | All SQL: schema, CRUD, toggle, streaks, completion rate, CSV export. |
| `db/db_test.go`    | DB tests. Every DB behavior has a test here.                         |
| `models/habit.go`  | `Habit` and `HabitWithStats` structs.                                |
| `ui/home.go`       | Tabs (Habits, Archive, Analyse) and the habit card.                  |
| `ui/habit_form.go` | Add and edit dialog. Input rules live in `habitFormInput`.           |
| `ui/details.go`    | "Log details" dialog and `detailsVisible`.                           |
| `ui/analyse.go`    | Analyse tab cards and `formatPercent`.                               |
| `ui/export.go`     | CSV save dialog.                                                     |
| `ui/colors.go`     | Color palette: names shown, hex stored.                              |
| `ui/buttons.go`    | `pointerButton`: buttons that show the hand cursor.                  |
| `ui/*_test.go`     | Tests for pure helpers. The widget code itself is not unit-tested.   |
| `docs/`            | Product, architecture, UI, TODO, and this guide.                     |

## Rules that bite

- **Test first.** Write the failing test before the code, then run `make test` and confirm it fails.
- **No text fields in the card list.** They block the mouse wheel. Put inputs in a dialog, as "Log details" does.
- **Use the pointer wrappers.** Use `newPointerButton` and `newPointerButtonWithIcon`, not `widget.NewButton`, so the hand cursor appears.
- **Dates.** Log dates are local `YYYY-MM-DD`. `created_at` is UTC RFC3339.
- **CSV is a file format.** Users may rely on its columns. Add new columns only at the end. Never rename or reorder existing ones.
- **No migration system yet.** The schema is `CREATE ... IF NOT EXISTS` only. Before any schema change, add a versioned migration step and a test for it.
- **Foreign keys** are enforced through the DSN pragma in `Open`. Do not remove it.
- **One DB connection** (`SetMaxOpenConns(1)`). Keep it that way unless you add a write-contention test.
- **Every action calls `refresh()`**, which re-queries everything. That's fine at this data size.
- **Logic goes in pure helpers.** Put decisions in small functions (`parseValue`, `habitFormInput`, `detailsVisible`, `formatPercent`, `resolveDBPath`) so they can be tested. Keep widget code thin.

## Recipe: add a feature

1. Branch: `git checkout -b feature/<name>`.
2. Write a failing DB test in `db/db_test.go`. Run `make test` and confirm it fails.
3. Implement it in `db/db.go` until `make test` passes.
4. For UI logic, write a pure helper and its test in `ui/`, then write the widget code.
5. Run `make check`.
6. Run the manual checklist in `docs/MANUAL_TESTS.md` for anything you touched.
7. Update `docs/USER_FLOW.md`, `docs/UI_DESIGN.md`, `docs/ARCHITECTURE.md`, and `docs/TODO.md`.
8. Commit, then merge with `git merge --ff-only`.

## Worked example: a Delete button

Deleting a habit is a good first feature. `DeleteHabit` already exists in the DB.

1. Test first: `DeleteHabit` on an archived habit removes it from `ListArchivedWithStats`. Also test that its logs are gone (the foreign keys test already covers this).
2. In `ui/home.go`, add a delete button to archived cards only. Use `dialog.ShowConfirm`, the same way archive does.
3. Update the docs and add the Delete steps to `docs/MANUAL_TESTS.md`.

## Known limitations

- Scrolling stops over text fields in the card list. The workaround is the "Log details" dialog. The root cause is not confirmed.
- The archived style is approximated with a "(archived)" label and disabled controls, not dimmed.
- Icon-only buttons have no accessibility labels.
- Android is unverified: the database path (`RootURI`) and the CSV save dialog.
- Desktop data saved in the old Fyne storage path is not migrated.
- The UI has no automated tests. Use the manual checklist.

## Diagram: the feature recipe

```mermaid
flowchart TD
  branch["Create a feature branch"] --> red["Write a failing test"]
  red --> run["make test: confirm it fails"]
  run --> impl["Implement until it passes"]
  impl --> check["make check"]
  check --> manual["Manual checklist for UI changes"]
  manual --> docs["Update docs"]
  docs --> merge["Commit, then merge fast-forward"]
```
