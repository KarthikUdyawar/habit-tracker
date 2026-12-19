# UI Design — Habit Tracker

Status: as-built. No design tokens file yet. Values are read from code.

## Theme

- Fyne `theme.DarkTheme()` set at startup. No light theme.
- Window: 400×700 default, not fixed size.

## Colors

Habit colors (picker shows the name; the database stores the hex):

| Name (shown)    | Hex     |
| --------------- | ------- |
| Green (default) | #4CAF50 |
| Blue            | #2196F3 |
| Orange          | #FF9800 |
| Pink            | #E91E63 |
| Purple          | #9C27B0 |
| Cyan            | #00BCD4 |
| Deep Orange     | #FF5722 |

Habits saved with a color outside this list show as Green in the picker. The palette lives in `ui/colors.go`.

- Each card has a 6px vertical stripe in the habit's color. Invalid hex falls back to the theme primary color.
- Title text is white.

## Typography

- Title: 24pt bold.
- Card name: bold label. Archived habits append " (archived)".
- Description: wrapped label, shown only when set.
- Stats: italic label.
- Status: plain label with emoji (✅ done, ⬜ not yet, 🗄 archived).

## Layout

- Header: title left, "Add Habit" button right.
- Body: vertical scroll of cards.
- Card, top to bottom:
  - Name row, with edit and archive/unarchive icons at right.
  - Description (optional).
  - Stats, status.
  - Toggle button: high importance when not done, low when done, disabled when archived.
  - Details (only when done today and not archived): value entry, note entry, "Save details" button.

## States

- Empty: centered text.
- Error loading: label with error text.
- Blank name, non-numeric value, DB error: error dialog.
- Archive: confirm dialog.
- Disabled: toggle (archived). Details are hidden, not disabled, when not done today or archived.

## Accessibility

- Not audited. Icon-only buttons (edit, archive, undo) have no text labels.
- "Dimmed" archived style is approximated with the "(archived)" label and disabled controls. A true opacity change needs a custom widget.
