package main

import "fmt"

// addHeat registers a heat using a single name for both the map key and the
// Name field, so the two can't drift. (This previously bit on Finals.)
func (t *Tournament) addHeat(name string, slots ...Slot) {
	t.Heats[name] = &Heat{Name: name, Slots: slots}
}

// from is shorthand for an AdvancingSlot: "place P out of heat H".
// For winners heats, places 1,2 advance and 3,4 drop to losers.
// For losers heats, places 1,2 advance and 3,4 are eliminated.
func from(heat string, place int) AdvancingSlot {
	return AdvancingSlot{FromHeat: heat, Place: place}
}

// NewTournament builds the full 16-player double-elimination bracket.
//
// Flow (4 players per heat, top 2 advance):
//
//	WINNERS  QF1..4 -> SF1,2 -> WinnersFinal -> GrandFinals
//	LOSERS   QF drops -> L1; L1 + SF drops -> L2; L2 -> L3;
//	         L3 + WinnersFinal drops -> LosersFinal -> GrandFinals
//
// Everyone is eliminated only after a second loss (bottom-2 in a losers heat).
//
// names is the 16-player roster; the four quarter-finals seed off it in order.
// A short or nil roster falls back to the placeholder names.
func NewTournament(names []string) *Tournament {
	if len(names) < numPlayers {
		names = defaultPlayerNames()
	}
	t := &Tournament{Heats: make(map[string]*Heat)}

	// --- Winners bracket: round 1 (the 16 seeds) ---
	t.addHeat("QuarterFinals-1", seeds(names[0:4]...)...)
	t.addHeat("QuarterFinals-2", seeds(names[4:8]...)...)
	t.addHeat("QuarterFinals-3", seeds(names[8:12]...)...)
	t.addHeat("QuarterFinals-4", seeds(names[12:16]...)...)

	// --- Winners bracket: round 2 (top 2 of each QF) ---
	t.addHeat("SemiFinals-1",
		from("QuarterFinals-1", 1), from("QuarterFinals-1", 2),
		from("QuarterFinals-2", 1), from("QuarterFinals-2", 2))
	t.addHeat("SemiFinals-2",
		from("QuarterFinals-3", 1), from("QuarterFinals-3", 2),
		from("QuarterFinals-4", 1), from("QuarterFinals-4", 2))

	// --- Winners final (top 2 of each SF) ---
	t.addHeat("WinnersFinal",
		from("SemiFinals-1", 1), from("SemiFinals-1", 2),
		from("SemiFinals-2", 1), from("SemiFinals-2", 2))

	// --- Losers round 1 (bottom 2 of each QF) ---
	t.addHeat("Losers1-1",
		from("QuarterFinals-1", 3), from("QuarterFinals-1", 4),
		from("QuarterFinals-2", 3), from("QuarterFinals-2", 4))
	t.addHeat("Losers1-2",
		from("QuarterFinals-3", 3), from("QuarterFinals-3", 4),
		from("QuarterFinals-4", 3), from("QuarterFinals-4", 4))

	// --- Losers round 2 (L1 survivors meet the SF drop-downs) ---
	t.addHeat("Losers2-1",
		from("Losers1-1", 1), from("Losers1-1", 2),
		from("SemiFinals-1", 3), from("SemiFinals-1", 4))
	t.addHeat("Losers2-2",
		from("Losers1-2", 1), from("Losers1-2", 2),
		from("SemiFinals-2", 3), from("SemiFinals-2", 4))

	// --- Losers round 3 (L2 survivors) ---
	t.addHeat("Losers3",
		from("Losers2-1", 1), from("Losers2-1", 2),
		from("Losers2-2", 1), from("Losers2-2", 2))

	// --- Losers final (L3 survivors meet the WinnersFinal drop-downs) ---
	t.addHeat("LosersFinal",
		from("Losers3", 1), from("Losers3", 2),
		from("WinnersFinal", 3), from("WinnersFinal", 4))

	// --- Grand finals (WinnersFinal top 2 + LosersFinal top 2), ranked 1-4 ---
	t.addHeat("GrandFinals",
		from("WinnersFinal", 1), from("WinnersFinal", 2),
		from("LosersFinal", 1), from("LosersFinal", 2))

	return t
}

// seeds turns player names into SeedSlots for a heat's initial slots.
func seeds(names ...string) []Slot {
	slots := make([]Slot, len(names))
	for i, n := range names {
		slots[i] = SeedSlot{PlayerName: n}
	}
	return slots
}

// sanity-check: fail loudly at startup if the layout references a heat that
// wasn't wired (or vice versa), so the two definitions can't silently diverge.
func (t *Tournament) validateLayout() error {
	for _, id := range playOrder {
		if _, ok := t.Heats[id]; !ok {
			return fmt.Errorf("layout references heat %q that doesn't exist", id)
		}
	}
	if len(playOrder) != len(t.Heats) {
		return fmt.Errorf("layout has %d heats but tournament wired %d", len(playOrder), len(t.Heats))
	}
	return nil
}
