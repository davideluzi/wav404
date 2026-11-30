package main

import (
	"os"
	"testing"

	"github.com/davideluzi/wav404/sp404sx"
)

// captureNotices records the notices the GUI shows instead of opening dialogs.
func captureNotices(g *gui) *[]string {
	var titles []string
	g.notify = func(title, _ string) { titles = append(titles, title) }
	return &titles
}

func TestCardRemovedResetsUI(t *testing.T) {
	g, root := newTestGUI(t)
	notices := captureNotices(g)
	g.selectPad(sp404sx.PadIndex('A', 10))

	g.cardsChanged(nil) // the card is gone

	if g.card != nil || g.selected != -1 {
		t.Fatalf("card = %v, selected = %d after removal", g.card, g.selected)
	}
	if !g.tiles[9].tile.empty {
		t.Error("tile A10 still shows the removed sample")
	}
	if g.cards.Selected != "" || contains(g.cards.Options, root) {
		t.Errorf("card list = %q, selected %q", g.cards.Options, g.cards.Selected)
	}
	if g.info.Text != noCardText {
		t.Errorf("info = %q", g.info.Text)
	}
	if len(*notices) != 1 || (*notices)[0] != "Card removed" {
		t.Errorf("notices = %q", *notices)
	}
	if !contains(g.watchRoots(), root) {
		t.Error("the removed card is not watched for its return")
	}
}

// A card edited on the sampler is read again when it comes back.
func TestCardReinsertedReloads(t *testing.T) {
	g, root := newTestGUI(t)
	notices := captureNotices(g)
	g.cardsChanged(nil)

	// edit on the device: pad A10 is cleared
	c, err := sp404sx.OpenCard(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Clear(sp404sx.PadIndex('A', 10)); err != nil {
		t.Fatal(err)
	}

	g.cardsChanged([]string{root})

	if g.card == nil || g.card.Root != root {
		t.Fatalf("card not reopened: %v", g.card)
	}
	if !g.card.Info.Pads[sp404sx.PadIndex('A', 10)].Empty() || !g.tiles[9].tile.empty {
		t.Error("the device edit is not shown")
	}
	if g.cards.Selected != root {
		t.Errorf("selected card = %q", g.cards.Selected)
	}
	if len(*notices) != 2 || (*notices)[1] != "Card reloaded" {
		t.Errorf("notices = %q", *notices)
	}
}

func TestNewCardIsOpened(t *testing.T) {
	g, root := newTestGUI(t)
	notices := captureNotices(g)
	g.cardsChanged(nil)
	other := fakeCard(t)

	g.cardsChanged([]string{other})

	if g.card == nil || g.card.Root != other {
		t.Fatalf("new card not opened: %v", g.card)
	}
	if contains(g.watchRoots(), root) {
		t.Error("still waiting for the old card")
	}
	if len(*notices) != 2 || (*notices)[1] != "Card loaded" {
		t.Errorf("notices = %q", *notices)
	}
}

func TestCardStillPresentChangesNothing(t *testing.T) {
	g, root := newTestGUI(t)
	notices := captureNotices(g)
	g.selectPad(3)
	card := g.card

	g.cardsChanged([]string{root})

	if g.card != card || g.selected != 3 || len(*notices) != 0 {
		t.Errorf("card %p→%p, selected %d, notices %q", card, g.card, g.selected, *notices)
	}
}

// Only a card that was just inserted opens by itself: another card that was
// already there stays in the list for the user to pick.
func TestKnownCardIsNotOpened(t *testing.T) {
	g, root := newTestGUI(t)
	notices := captureNotices(g)
	other := fakeCard(t)
	g.cardsChanged([]string{root, other})
	if g.card == nil || g.card.Root != root {
		t.Fatalf("card = %v, want the first card", g.card)
	}
	g.cardsChanged([]string{other}) // root removed, other already known

	if g.card != nil {
		t.Fatalf("card = %v, want none", g.card.Root)
	}
	if !contains(g.cards.Options, other) {
		t.Errorf("card list = %q", g.cards.Options)
	}
	if len(*notices) != 1 || (*notices)[0] != "Card removed" {
		t.Errorf("notices = %q", *notices)
	}
}

// While an import or export runs the card is in use: the change waits.
func TestCardChangeWaitsForTask(t *testing.T) {
	g, _ := newTestGUI(t)
	notices := captureNotices(g)
	g.busy = true
	g.cardsChanged(nil)
	if g.card == nil || len(*notices) != 0 {
		t.Fatal("card closed while a task was running")
	}
	g.busy = false
	g.cardsChanged(nil)
	if g.card != nil {
		t.Fatal("card still open after the task")
	}
}

func TestScanFindsCardRemovedFromDisk(t *testing.T) {
	g, root := newTestGUI(t)
	notices := captureNotices(g)
	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}
	g.cardsChanged(findCards(g.watchRoots()))
	if g.card != nil || len(*notices) != 1 {
		t.Errorf("card = %v, notices = %q", g.card, *notices)
	}
}
