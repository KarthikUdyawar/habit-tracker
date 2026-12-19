# Manual UI Checklist

The UI has no automated tests. Run these before merging any UI change.

Setup: `make run`. For predictable results, start from a fresh database with `make db-reset CONFIRM=1`.

## Add and edit

- [ ] Add a habit with description and color. The card shows a color stripe and the description.
- [ ] Add a habit with no description. No description line appears.
- [ ] Submit a blank name (empty or spaces). An error dialog appears and no habit is created.
- [ ] Edit a habit. The form pre-fills name, description, and color. Changes save.

## Toggle and details

- [ ] Not-done habit: no "Log details" button.
- [ ] Toggle Today. Status shows "Done today" and "Log details" appears.
- [ ] Log details: enter `5.2` and a note, tap Save. Restart the app. Reopen the dialog and confirm the values are there.
- [ ] Enter `abc` as the value. An error dialog appears and the saved value does not change.
- [ ] Cancel the details dialog. Nothing is saved.
- [ ] Toggle Today again. Status shows "Not yet" and "Log details" disappears.

## Archive and unarchive

- [ ] Archive a habit. It leaves the Habits tab and appears in Archive with "(archived)".
- [ ] In Archive, the toggle is disabled and there is no "Log details" button.
- [ ] Unarchive it. It returns to the Habits tab.
- [ ] With no archived habits, Archive shows "No archived habits."

## Analyse and export

- [ ] Analyse shows one card per active habit with a completion percentage and current streak.
- [ ] Toggle a habit done, open Analyse. The streak and percentage update.
- [ ] Export CSV, save to the desktop, and open the file. Every habit appears, including habits with no logs.
- [ ] Open the Export CSV dialog and cancel. No error appears.

## Interaction

- [ ] Buttons show the hand cursor on hover.
- [ ] Scroll the Habits list with the cursor over a card's text and buttons. The list moves.

## Pass criteria

Every box checked. Record the first failing item and what you saw.

## Diagram: test order

```mermaid
flowchart TD
  setup["make run on a fresh database"] --> add["Add and edit"]
  add --> toggle["Toggle and details"]
  toggle --> archive["Archive and unarchive"]
  archive --> analyse["Analyse and export"]
  analyse --> interact["Cursor and scrolling"]
  interact --> result{"All boxes checked?"}
  result -->|yes| pass(["Pass"])
  result -->|no| record["Record first failing item"]
```
