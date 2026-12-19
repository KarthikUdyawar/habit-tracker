# User Flow — Habit Tracker

Status: as-built.

## Entry

App opens to the home screen. Empty state shows "No habits yet. Tap + to add your first habit."

## Flows

### Add habit

1. Tap **Add Habit**.
2. Dialog: Name, Description, Color.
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
2. Confirm dialog.
3. Habit stays in the list marked "(archived)" with "🗄 Archived" status. Toggle and details are disabled.

### Unarchive habit

1. Tap the undo icon on an archived card.
2. Habit returns to normal.

## Error paths

- DB error on load: home shows "Error loading habits: ...".
- DB error on toggle, save, archive, or unarchive: error dialog.
- Blank name on add or edit: error dialog.
- Non-numeric value: error dialog.

## Not in UI

- Delete habit (the DB method exists; no button).
- Edit past days' details.
