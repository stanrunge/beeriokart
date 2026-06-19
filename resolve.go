package main

import "fmt"

func (t *Tournament) resolveSlot(slot AdvancingSlot) (string, error) {
	heat, ok := t.Heats[slot.FromHeat]
	if !ok {
		return "", fmt.Errorf("heat %q not found", slot.FromHeat)
	}

	if !heat.Played {
		return "", fmt.Errorf("heat %q hasn't been played yet", heat.Name)
	}

	index := slot.Place - 1
	if index < 0 || index >= len(heat.Slots) {
		return "", fmt.Errorf("invalid place %d in heat %q", slot.Place, heat.Name)
	}
	target := heat.Slots[index]

	switch s := target.(type) {
	case SeedSlot:
		return s.PlayerName, nil
	case AdvancingSlot:
		return t.resolveSlot(s)
	default:
		return "", fmt.Errorf("unknown slot type in heat %q", heat.Name)
	}
}
