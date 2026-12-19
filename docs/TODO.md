# TODO — Habit Tracker

Known issues from reading the code. Docs-only sprint: nothing here is fixed yet.

Rule for every item: write a failing test first (TDD). Test infra does not exist yet, so the first item is setup.

## P0 — Correctness

1. **Set up test harness.** `go test ./...` runs. Add one passing test for `db.Open` on a temp dir.
2. **Enable foreign keys.** Add `PRAGMA foreign_keys=ON` (or DSN `_pragma`). Test: deleting a habit removes its logs.
3. **Stop swallowing errors.** `ArchiveHabit` error ignored in `home.go`. Test: failed archive shows error.
4. **Check `UpdateHabit` rows affected.** Test: update of missing id returns error.
5. **Check `rows.Err()`** in `ListHabits`. Test: scan error propagates.
6. **Trim name.** Reject whitespace-only names. Test: `"   "` shows "Missing name".
7. **Confirm DB path on desktop.** Run app, find `habits.db`. Update README or code to match. Test: `getDBPath` returns expected path on a stubbed storage.

## P1 — Data model

1. **Decide on `completed`.** Either set `completed=0` on untoggle instead of deleting, or drop the column. Test: streak and total unchanged after toggle on/off.
2. **Decide on `value` and `note`.** Drop them or wire them up. Do not leave unused columns.
3. **Remove dead code.** `DeleteHabit` has no caller; `HabitLog` model unused. Test: build passes after removal.

## P2 — UI gaps

1. **Show color on card.** Test: card renders habit color (unit test on card builder or visual check).
2. **Show description on card.** Test: description text present when set.
3. **Unarchive and view archived.** Test: archived habit reappears after unarchive.
4. **Remove duplicate `OnSubmit`** in `habit_form.go`. Test: form submit creates one habit.

## P3 — Repo hygiene

1. **Check `build/Habit_Tracker.apk` in git.** If tracked, remove from index and add to `.gitignore`. Not a test item; verify with `git ls-files`.
2. **Add `.gitignore`.** Ignore `build/`, `*.db`, `*.db-wal`, `*.db-shm`.

## Unverified

- Git history and whether tests exist elsewhere. Tree shows none.
- Desktop DB path (item 7).

## Sprint status: feature/X1-data-model-cleanup

Done:

- 1 Test harness (`db/db_test.go`)
- 2 Foreign keys enabled
- 3 Archive error surfaced in UI
- 4 Missing-ID errors from `UpdateHabit` and `ArchiveHabit`
- 6 Blank names rejected on create
- 6b Blank names rejected on update
- 8 Untoggle keeps row with `completed = 0`
- 9 `SetLogDetails` stores value and note (DB only; no UI yet)
- 5 `rows.Err()` check in `ListHabits`
- 7 Desktop DB path resolved (`resolveDBPath`), tested
- 10 Removed unused `models.HabitLog`

Not done:

- 9 UI inputs for value and note.

## Sprint status: feature/X2-ui-gaps

Done (automated checks pass; manual UI checks pending):

- 11 Color stripe and description on card
- 12 Unarchive and view archived (archived habits stay in the list, flagged)
- 13 Duplicate `OnSubmit` removed; form rewritten
- 14 Value and note inputs on card (`GetTodayLog` + `SetLogDetails`)

Not done:

- Dimmed archived style (needs custom widget; approximated with label and disabled controls)
- Accessibility labels on icon-only buttons

## Sprint status: feature/X2-ui-gaps (closing)

Done:

- 11 Color stripe and description on card
- 12 Unarchive and view archived (flagged in list)
- 13 Duplicate `OnSubmit` removed; form logic in `habitFormInput`, tested
- 14 Value and note via "Log details" dialog (`GetTodayLog`, `SetLogDetails`)
- Color names in dropdown (`ui/colors.go`, tested)
- Pointer cursor on buttons (`ui/buttons.go`)
- Scroll workaround: no text fields in the card list

Deferred to next sprint:

- Dimmed archived style (needs custom widget)
- Accessibility labels on icon-only buttons
- Root cause of wheel blocking inside card fields (workaround in place)

## Sprint status: feature/X3-archive-export-analyse

Done (automated checks pass; manual checks pending):

- Archive tab: active list excludes archived; Archive tab lists them with unarchive.
- CSV export: every habit, one row per log, habits without logs included.
- Analyse tab: 30-day completion rate and current streak per habit.
- "Export CSV" button on Analyse tab.

Not done:

- Charts and heatmaps (next analyse sprint).
- Android save dialog for export (unverified).
- Delete habit button (DB method exists).

## Diagram: how to take an item

```mermaid
flowchart TD
  pick["Pick the next item"] --> red["Write a failing test"]
  red --> fail{"make test fails?"}
  fail -->|no| red
  fail -->|yes| fix["Write the fix"]
  fix --> green{"make test passes?"}
  green -->|no| fix
  green -->|yes| check["make check"]
  check --> update["Update this file and the docs"]
```
