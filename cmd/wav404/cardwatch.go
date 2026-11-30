package main

import (
	"slices"
	"time"

	"fyne.io/fyne/v2"
)

// cardPollInterval is how often the mount points are checked for cards
// coming and going.
const cardPollInterval = time.Second

// watchCards checks for cards inserted or removed while the app runs, so the
// UI never shows a card that is gone, and a card edited on the sampler is
// read again when it comes back.
func (g *gui) watchCards(every time.Duration) {
	go func() {
		for range time.Tick(every) {
			var roots []string
			fyne.DoAndWait(func() { roots = g.watchRoots() })
			// off the UI thread: a slow or vanished volume may block
			found := findCards(append(mountPoints(), roots...))
			fyne.DoAndWait(func() { g.cardsChanged(found) })
		}
	}()
}

// watchRoots are the folders checked besides the usual mount points: the
// open card and a removed one, which may be folders opened by hand.
func (g *gui) watchRoots() []string {
	var roots []string
	if g.card != nil {
		roots = append(roots, g.card.Root)
	}
	if g.lostRoot != "" {
		roots = append(roots, g.lostRoot)
	}
	return roots
}

// cardsChanged updates the UI to the cards now present (found): a removed
// card is closed, and a card just inserted is opened if none is open.
func (g *gui) cardsChanged(found []string) {
	if g.busy {
		return // an import or export is using the card; check again later
	}
	known := g.knownCards
	g.knownCards = found
	if g.card != nil && !contains(found, g.card.Root) {
		root := g.card.Root
		g.closeCard()
		g.lostRoot = root
		g.notify("Card removed", "The SP-404SX card was removed:\n"+root+
			"\n\nInsert it again and wav404 will read it again.")
	}
	if !slices.Equal(g.cards.Options, found) {
		g.cards.SetOptions(found) // redraws the list: only when it changed
	}
	if g.card != nil {
		return
	}
	for _, root := range found {
		if contains(known, root) {
			continue // not new: the user picks it from the list
		}
		reloaded := root == g.lostRoot
		if err := g.openCard(root); err != nil {
			g.showError(err)
			return
		}
		if reloaded {
			g.notify("Card reloaded", "The SP-404SX card is back and was read again:\n"+root)
		} else {
			g.notify("Card loaded", "SP-404SX card found:\n"+root)
		}
		return
	}
}

// closeCard forgets the open card and shows an empty UI.
func (g *gui) closeCard() {
	g.stopPlayback()
	g.invalidatePanel()
	g.invalidateSamples()
	g.card, g.selected, g.dropPad = nil, -1, -1
	g.cards.ClearSelected()
	g.refresh()
}
