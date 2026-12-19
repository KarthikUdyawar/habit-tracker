# Roadmap — Habit Tracker

Status: planning. Items marked Done are in `main`.

## Done

- Habits: create, edit, archive, unarchive, toggle today.
- Color per habit, picked by name.
- Optional description, shown on the card.
- Optional value and note per day, via a "Log details" dialog.
- Streaks, best streak, total completions.
- Archive tab.
- Analyse tab: 30-day completion rate and current streak per habit.
- CSV export of all habits and logs.
- Foreign keys enforced; DB tests for the data layer.

## Next: polish and safety (small, test-first)

1. **Delete habit button** on archived cards. `DeleteHabit` already exists.
2. **Database backup on launch.** Copy `habits.db` before any future schema change.
3. **Migration system.** Versioned migrations with a test, before the next schema change.
4. **Accessibility labels** on icon-only buttons (edit, archive, undo).
5. **Dimmed archived style.** Needs a custom widget; currently a label and disabled controls.

## Later: analysis

1. **Charts.** Bar or line chart for completion over time, per habit.
2. **Calendar heatmap** of done days.
3. **Value and note history** per habit, with a simple trend.
4. **Analyse windows.** Choose 7, 30, or 90 days instead of a fixed 30.

## Later: data and platform

1. **Import CSV.** Round-trip the export format; validate before writing.
2. **Android verification.** Confirm the database path and the CSV save dialog on a device.
3. **Migrate old desktop data.** Copy from the old Fyne storage path to `~/.habit-tracker`.
4. **Reminders.** Local notification at a chosen time, if the platform supports it.

## Known limitations

- Scrolling stops over text fields inside the card list. Workaround: "Log details" dialog. Root cause not confirmed.
- No automated UI tests. Use `docs/MANUAL_TESTS.md`.
- `ListWithStats` runs several queries per habit. Fine for tens of habits; revisit at hundreds.
- Edits to past days are not supported.

## Not planned

- Accounts, sync, or cloud storage. The app is local-first by design.

## Diagram: where things stand

```mermaid
flowchart LR
  done["Done: habits, archive, analyse, CSV, Android APK"] --> next["Next: delete, backup, migrations, a11y"]
  next --> later["Later: charts, import, reminders, Android checks"]
  later --> never["Not planned: accounts, sync, cloud"]
```
