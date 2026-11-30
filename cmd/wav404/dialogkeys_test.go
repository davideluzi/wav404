package main

import (
	"errors"
	"testing"

	"fyne.io/fyne/v2"

	"github.com/davideluzi/wav404/sp404sx"
)

func press(g *gui, key fyne.KeyName) {
	g.win.Canvas().OnTypedKey()(&fyne.KeyEvent{Name: key})
}

func TestEnterConfirms(t *testing.T) {
	for _, key := range []fyne.KeyName{fyne.KeyReturn, fyne.KeyEnter} {
		g, _ := newTestGUI(t)
		confirmed := 0
		g.showConfirm("Clear pad?", "Delete it?", "Clear", func() { confirmed++ })
		press(g, key)
		if confirmed != 1 || len(g.dialogs) != 0 {
			t.Errorf("%s: confirmed %d times, %d dialogs open", key, confirmed, len(g.dialogs))
		}
		press(g, key) // the dialog is closed: nothing happens again
		if confirmed != 1 {
			t.Errorf("%s: confirmed again after closing", key)
		}
	}
}

func TestEscapeCancels(t *testing.T) {
	g, _ := newTestGUI(t)
	confirmed := false
	g.showConfirm("Clear pad?", "Delete it?", "Clear", func() { confirmed = true })
	press(g, fyne.KeyEscape)
	if confirmed || len(g.dialogs) != 0 {
		t.Errorf("confirmed = %v, %d dialogs open", confirmed, len(g.dialogs))
	}
}

// Space plays the pad only when no dialog is open.
func TestSpaceIgnoredUnderDialog(t *testing.T) {
	g, _ := newTestGUI(t)
	g.selectPad(sp404sx.PadIndex('A', 10))
	g.showConfirm("Clear pad?", "Delete it?", "Clear", func() {})
	press(g, fyne.KeySpace)
	if g.playing >= 0 {
		t.Error("space played the pad under a dialog")
	}
	press(g, fyne.KeyEscape)
	press(g, fyne.KeySpace)
	if g.playing < 0 {
		t.Error("space does not play after the dialog closed")
	}
}

// Enter closes the dialog on top, then the one below.
func TestEnterClosesErrorThenConfirm(t *testing.T) {
	g, _ := newTestGUI(t)
	confirmed := false
	g.showConfirm("Replace sample?", "Sure?", "Replace", func() { confirmed = true })
	g.showError(errors.New("boom"))
	press(g, fyne.KeyReturn)
	if confirmed || len(g.dialogs) != 1 {
		t.Fatalf("after first Enter: confirmed = %v, %d dialogs", confirmed, len(g.dialogs))
	}
	press(g, fyne.KeyReturn)
	if !confirmed || len(g.dialogs) != 0 {
		t.Errorf("after second Enter: confirmed = %v, %d dialogs", confirmed, len(g.dialogs))
	}
}

// A card notice closed out of order leaves the others working.
func TestNoticeClosesWithEnter(t *testing.T) {
	g, _ := newTestGUI(t)
	g.notify("Card removed", "gone")
	g.notify("Card reloaded", "back") // replaces the first
	if len(g.dialogs) != 1 {
		t.Fatalf("%d dialogs open", len(g.dialogs))
	}
	press(g, fyne.KeyEnter)
	if len(g.dialogs) != 0 {
		t.Errorf("%d dialogs open", len(g.dialogs))
	}
}
