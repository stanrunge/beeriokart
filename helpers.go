package main

// slotName resolves a slot to a player name, or "(TBD)" if not yet known.
func slotName(t *Tournament, slot Slot) string {
	switch s := slot.(type) {
	case SeedSlot:
		return s.PlayerName
	case AdvancingSlot:
		name, err := t.resolveSlot(s)
		if err != nil {
			return "(TBD)"
		}
		return name
	default:
		return "(unknown)"
	}
}
