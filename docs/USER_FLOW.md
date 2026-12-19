# User Flow — Habit Tracker

Status: as-built.

## Entry

App opens to the Habits tab. Tabs: **Habits**, **Archive**, **Analyse**.

## Habits tab

Shows active habits only. Empty state: "No habits yet. Tap + to add your first habit."

### Add habit

1. Tap **Add Habit**.
2. Dialog: Name, Description, Color (picked by name).
3. Submit. A blank name shows an error dialog and nothing is saved. Otherwise the dialog closes and the list refreshes.

### Edit habit

1. Tap the edit icon on a card.
2. Same dialog, prefilled.
3. Submit saves.

### Toggle today

1. Tap **Toggle Today**.
2. Done becomes not done, and not done becomes done. The log row is kept; only `completed` changes.
3. Card updates streak, total, and status.

### Log today's details

1. With the habit done today and not archived, tap **Log details**.
2. Dialog opens with optional Value (number, e.g. `5.2`) and Note.
3. Tap **Save**. A non-number value shows an error dialog and nothing is saved.
4. Cancel closes the dialog without saving.
5. The button is hidden when the habit is not done today or is archived.

### Archive habit

1. Tap the trash icon.
2. Confirm. The habit moves to the Archive tab.

## Archive tab

Shows archived habits only. Empty state: "No archived habits."

### Unarchive habit

1. Tap the undo icon on an archived card.
2. Habit moves back to the Habits tab.

## Analyse tab

One card per active habit: completion percentage over the last 30 days (today included) and current streak.

### Export CSV

1. Tap **Export CSV**.
2. Save dialog suggests `habits.csv`. Choose a location.
3. Every habit appears, including ones with no logs. One row per log; a habit with no logs has one row with empty date and log fields.
4. Cancelling the save dialog does nothing.

## Error paths

- DB error on load: that tab shows "Error loading ...".
- DB error on any action: error dialog.
- Blank name on add or edit: error dialog.
- Non-numeric value: error dialog.
- Export write failure: error dialog.

## Not in UI

- Delete habit (DB method exists; no button).
- Edit past days' details.
- Charts and heatmaps (planned for a later sprint).

## Diagram: main flow

```mermaid
flowchart TD
  start(["Open app"]) --> habits["Habits tab"]
  habits -->|Add Habit| form["Form: name, description, color"]
  form -->|Save| habits
  habits -->|Toggle Today| done{"Done today?"}
  done -->|yes| logBtn["Log details button"]
  logBtn --> dialog["Dialog: value and note"]
  dialog -->|Save| habits
  habits -->|trash icon, confirm| archive["Archive tab"]
  archive -->|undo icon| habits
  start --> analyse["Analyse tab"]
  analyse -->|Export CSV| save["Save dialog"]
  save --> csv[("habits.csv")]
```
