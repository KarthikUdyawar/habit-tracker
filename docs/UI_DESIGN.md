# UI Design — Habit Tracker

Status: as-built. No design tokens file yet. Values below are read from code.

## Theme

- Fyne `theme.DarkTheme()` set at startup. No light theme.
- Window: 400×700 default, not fixed size.

## Colors

Habit colors (picker options, also stored per habit):

| Name            | Hex     |
| --------------- | ------- |
| Green (default) | #4CAF50 |
| Blue            | #2196F3 |
| Orange          | #FF9800 |
| Pink            | #E91E63 |
| Purple          | #9C27B0 |
| Cyan            | #00BCD4 |
| Deep orange     | #FF5722 |

Title text is white. Card color is not rendered yet (see `TODO.md`).

## Typography

- Title: 24pt bold.
- Card name: bold label.
- Stats: italic label.
- Status: plain label with emoji (✅ / ⬜).

## Layout

- Header: title left, "Add Habit" button right.
- Body: vertical scroll of cards.
- Card: name row (edit, archive icons at right), stats, status, toggle button.
- Toggle button: high importance when not done, low when done.

## States

- Empty: centered text.
- Error loading: label with error text.
- Missing name: info dialog.
- Confirm archive: confirm dialog.

## Accessibility

- Not audited. Icon-only buttons (edit, archive) have no text label.
