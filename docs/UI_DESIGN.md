# UI Design — Habit Tracker

Status: as-built. No design tokens file yet. Values are read from code.

## Theme

- Fyne `theme.DarkTheme()` set at startup. No light theme.
- Window: 400×700 default, not fixed size.

## Colors

The picker shows the name; the database stores the hex.

| Name (shown)    | Hex     |
| --------------- | ------- |
| Green (default) | #4CAF50 |
| Blue            | #2196F3 |
| Orange          | #FF9800 |
| Pink            | #E91E63 |
| Purple          | #9C27B0 |
| Cyan            | #00BCD4 |
| Deep Orange     | #FF5722 |

- Each habit card has a 6px vertical stripe in its color. Invalid hex falls back to the theme primary color.
- Habits saved with a color outside this list show as Green in the picker. The palette lives in `ui/colors.go`.
- Title text is white.

## Layout

- Three tabs: **Habits**, **Archive**, **Analyse**.
- Habits tab header: title left, "Add Habit" right.
- Analyse tab header: "Export CSV" right.
- Each tab body is a vertical scroll of cards (or a centered empty message).

### Habit card, top to bottom

1. Name row, with edit and archive/unarchive icons at right. Archived habits append " (archived)".
2. Description (optional, wrapped).
3. Stats line (streak, best, total), italic.
4. Status: ✅ done today, ⬜ not yet, 🗄 archived.
5. Toggle button: high importance when not done, low when done, disabled when archived.
6. "Log details" button, only when done today and not archived. Opens a dialog.

Text fields are not placed inside the card list, because they blocked the mouse wheel.

## Typography

- Title: 24pt bold.
- Card name: bold label.
- Stats: italic label.

## Pointer cursor

Buttons use `pointerButton` (`ui/buttons.go`) to show the hand cursor on desktop.

## States

- Empty: centered message per tab.
- Load error: label with error text in the affected tab.
- Blank name, non-numeric value, DB or export error: error dialog.
- Archive: confirm dialog.
- Export: save dialog, then an information dialog on success.

## Accessibility

- Not audited. Icon-only buttons (edit, archive, undo) have no text labels.
- "Dimmed" archived style is approximated with the "(archived)" label and disabled controls.

## Diagram: habit card

```mermaid
flowchart TB
  card["Habit card"] --> name["Name row: edit and archive or undo"]
  card --> desc["Description, if set"]
  card --> stats["Stats: streak, best, total"]
  card --> status["Status: done, not yet, or archived"]
  card --> toggle["Toggle Today button"]
  card --> log["Log details button, only if done today and active"]
```
