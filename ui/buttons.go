package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

// pointerButton is a widget.Button that shows the pointing-hand cursor on desktop.
type pointerButton struct {
	*widget.Button
}

func newPointerButton(label string, tapped func()) *pointerButton {
	b := &pointerButton{Button: widget.NewButton(label, tapped)}
	b.ExtendBaseWidget(b)
	return b
}

func newPointerButtonWithIcon(label string, icon fyne.Resource, tapped func()) *pointerButton {
	b := &pointerButton{Button: widget.NewButtonWithIcon(label, icon, tapped)}
	b.ExtendBaseWidget(b)
	return b
}

func (b *pointerButton) Cursor() desktop.Cursor {
	return desktop.PointerCursor
}
