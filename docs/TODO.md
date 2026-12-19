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
