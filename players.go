package main

import (
	"encoding/json"
	"os"
)

// numPlayers is the fixed field size for the 16-player double-elim bracket.
const numPlayers = 16

const playersFile = "players.json"

// defaultPlayerNames returns the placeholder roster "Player A".."Player P",
// used until the host sets real names from the UI.
func defaultPlayerNames() []string {
	names := make([]string, numPlayers)
	for i := range names {
		names[i] = "Player " + string(rune('A'+i))
	}
	return names
}

// loadPlayerNames reads the persisted roster, falling back to the placeholder
// names if the file is missing or doesn't hold exactly numPlayers names.
func loadPlayerNames() []string {
	data, err := os.ReadFile(playersFile)
	if err != nil {
		return defaultPlayerNames()
	}
	var names []string
	if err := json.Unmarshal(data, &names); err != nil || len(names) != numPlayers {
		return defaultPlayerNames()
	}
	return names
}

func savePlayerNames(names []string) error {
	data, err := json.MarshalIndent(names, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(playersFile, data, 0644)
}
