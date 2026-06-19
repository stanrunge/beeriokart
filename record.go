package main

import (
	"fmt"
	"sort"
)

func (t *Tournament) recordResults(heatName string, positions []int) error {
	heat, ok := t.Heats[heatName]
	if !ok {
		return fmt.Errorf("heat %q not found", heatName)
	}
	if heat.Played {
		return fmt.Errorf("heat %q already played", heatName)
	}

	n := len(heat.Slots)
	if len(positions) != n {
		return fmt.Errorf("expected %d positions, got %d", n, len(positions))
	}

	// positions are arbitrary (bots create gaps); just require positive + distinct.
	seen := make(map[int]bool)
	for _, p := range positions {
		if p < 1 {
			return fmt.Errorf("position %d must be positive", p)
		}
		if seen[p] {
			return fmt.Errorf("position %d assigned twice", p)
		}
		seen[p] = true
	}

	// Build index list [0..n-1], sort it by the position of each slot ascending.
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	sort.Slice(idx, func(a, b int) bool {
		return positions[idx[a]] < positions[idx[b]]
	})

	// idx is now slot indices in finishing order.
	reordered := make([]Slot, n)
	for finishingPlace, slotIndex := range idx {
		reordered[finishingPlace] = heat.Slots[slotIndex]
	}

	heat.Slots = reordered
	heat.Played = true
	return nil
}
