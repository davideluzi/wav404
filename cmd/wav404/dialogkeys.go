package main

import (
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// openDialog is a dialog shown by the GUI and what its keys do; a nil
// action ignores the key.
type openDialog struct {
	enter, escape func()
}

// showDialog shows d and, while it is the top dialog, gives it the
// keyboard: Return/Enter calls enter and Escape calls escape.
func (g *gui) showDialog(d dialog.Dialog, enter, escape func()) {
	o := &openDialog{enter: enter, escape: escape}
	g.dialogs = append(g.dialogs, o)
	d.SetOnClosed(func() {
		g.dialogs = slices.DeleteFunc(g.dialogs, func(x *openDialog) bool { return x == o })
	})
	d.Show()
}

// typedKey handles the keys no widget takes: the top dialog gets them,
// else Space plays or stops the selected pad.
func (g *gui) typedKey(e *fyne.KeyEvent) {
	if n := len(g.dialogs); n > 0 {
		top := g.dialogs[n-1]
		switch e.Name {
		case fyne.KeyReturn, fyne.KeyEnter:
			if top.enter != nil {
				top.enter()
			}
		case fyne.KeyEscape:
			if top.escape != nil {
				top.escape()
			}
		}
		return
	}
	if e.Name == fyne.KeySpace {
		g.togglePlay()
	}
}

// showConfirm asks before an action; the button says what it does and
// there is no question-mark icon. Enter confirms, Escape cancels.
func (g *gui) showConfirm(title, message, action string, ok func()) {
	d := dialog.NewCustomConfirm(title, action, "Cancel", widget.NewLabel(message), func(yes bool) {
		if yes {
			ok()
		}
	}, g.win)
	g.showDialog(d, d.Confirm, d.Dismiss)
}

// showMessage shows a dialog with only an OK button; Enter or Escape closes it.
func (g *gui) showMessage(d dialog.Dialog) {
	g.showDialog(d, d.Hide, d.Hide)
}
