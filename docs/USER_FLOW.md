# User Flow — Habit Tracker

Status: as-built.

## Entry

App opens to the home screen. Empty state shows "No habits yet. Tap + to add your first habit."

## Flows

### Add habit

1. Tap **Add Habit**.
2. Dialog: Name, Description, Color.
3. Submit. Empty name shows "Missing name". Otherwise saved, dialog closes, list refreshes.

### Edit habit

1. Tap the edit icon on a card.
2. Same dialog, prefilled.
3. Submit saves. Color and description are saved but not shown on the card.

### Toggle today

1. Tap **Toggle Today**.
2. Done → becomes not done (row deleted). Not done → done.
3. Card updates streak, total, and status.

### Archive habit

1. Tap the trash icon.
2. Confirm dialog.
3. Habit disappears from the list. No way back in the UI.

## Error paths

- DB error on load: home shows "Error loading habits: ...".
- DB error on toggle: error dialog.
- DB error on save: error dialog.
- DB error on archive: silently ignored.

## Not in UI

- Delete habit.
- Unarchive.
- View archived.
- Edit past days.
