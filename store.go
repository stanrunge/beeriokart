package main

import (
	"encoding/json"
	"os"
)

const stateFile = "tournament.json"

// Persisted form: heat name -> ordered player names + played flag.
// We don't serialize Slots directly (interface types are awkward to unmarshal);
// instead we save the resolved names in finishing/seeding order, which is all
// we need to reconstruct display state.
type heatState struct {
	Names  []string `json:"names"`
	Played bool     `json:"played"`
}

func (t *Tournament) save() error {
	snapshot := make(map[string]heatState)
	for name, heat := range t.Heats {
		names := make([]string, len(heat.Slots))
		for i, slot := range heat.Slots {
			names[i] = slotName(t, slot)
		}
		snapshot[name] = heatState{Names: names, Played: heat.Played}
	}
	data, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(stateFile, data, 0644)
}

// load applies a saved snapshot onto a freshly-built tournament.
// For each played heat, it overwrites Slots with SeedSlots in saved order
// and marks it played, so resolution still works downstream.
func (t *Tournament) load() error {
	data, err := os.ReadFile(stateFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // no state yet, fresh tournament
		}
		return err
	}
	var snapshot map[string]heatState
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return err
	}
	for name, hs := range snapshot {
		heat, ok := t.Heats[name]
		if !ok || !hs.Played {
			continue
		}
		slots := make([]Slot, len(hs.Names))
		for i, n := range hs.Names {
			slots[i] = SeedSlot{PlayerName: n}
		}
		heat.Slots = slots
		heat.Played = true
	}
	return nil
}

func resetState() error {
	err := os.Remove(stateFile)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
