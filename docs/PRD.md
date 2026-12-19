# PRD — Habit Tracker

Status: as-built (describes current code, not target).

## Purpose

A local-first, offline habit tracker. One user, one device. Track daily habits, see streaks.

## Users

- Single person on a desktop or Android device.
- No accounts, no sync, no network.

## Goals (as built)

- Create, edit, and archive habits.
- Mark a habit done for today with one tap.
- Show current streak, best streak, and total completions per habit.
- Dark theme.
- Work fully offline.

## Non-goals (current)

- Sync, accounts, cloud backup.
- Reminders or notifications.
- Measurable (numeric) habits in the UI.
- Editing past days.

## Known gaps

See `TODO.md` for the bug and gap list.

## Unverified

- Desktop database path. Code uses Fyne storage root; README says `~/.habit-tracker`. Confirm by running on desktop.

## Diagram: context

```mermaid
flowchart LR
  user(["Person"]) -->|taps, types| app["Habit Tracker app"]
  app -->|reads and writes| file[("habits.db on the device")]
  app -->|exports| csv[("habits.csv")]
  app -. no network .- cloud["Cloud or sync"]
```
