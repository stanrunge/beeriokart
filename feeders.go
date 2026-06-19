package main

// feed describes where a heat slot's occupant comes from, used to draw the
// connector lines on the bracket. We only record (and therefore draw) feeds
// within the same bracket section, so the lines read as a clean left-to-right
// progression; cross-bracket feeds (winners->losers drops, and the grand-final
// convergence) are left unlinked to avoid clutter.
type feed struct {
	FromHeat string
}

// heatFeeders maps each heat ID to its per-slot feeders, indexed by slot. It is
// derived once from a fresh (unplayed) bracket so the canonical wiring is used
// regardless of live play state — once a heat is recorded its slots are
// reordered/resolved and lose their feeder identity — and from the layout's
// section membership so we know which feeds are winners->losers drops.
var heatFeeders = buildFeeders()

func buildFeeders() map[string][]feed {
	// Which section each heat displays in, taken from the layout.
	sectionLabel := make(map[string]string)
	for _, sec := range bracketLayout {
		for _, col := range sec.Columns {
			for _, h := range col.Heats {
				sectionLabel[h.ID] = sec.Label
			}
		}
	}

	feeders := make(map[string][]feed)
	fresh := NewTournament(nil) // canonical, unplayed wiring
	for id, heat := range fresh.Heats {
		feeds := make([]feed, len(heat.Slots))
		for i, slot := range heat.Slots {
			adv, ok := slot.(AdvancingSlot)
			if !ok {
				continue // seed slots (quarterfinals) have no feeder
			}
			if sectionLabel[adv.FromHeat] != sectionLabel[id] {
				continue // only link heats within the same bracket
			}
			feeds[i] = feed{FromHeat: adv.FromHeat}
		}
		feeders[id] = feeds
	}
	return feeders
}
