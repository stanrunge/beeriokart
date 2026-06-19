package main

import "sort"

// leaderRow is one player's standing in the global leaderboard.
type leaderRow struct {
	Rank     int
	Name     string
	Points   int  // cumulative across every heat the player has finished
	Played   int  // number of heats played
	Champion bool // true for the Grand Finals winner, once decided
}

// computeLeaderboard tallies a global score across every played heat. In an
// n-player heat the finisher in place p scores (n - p) points, so the heat
// winner takes the most and last place takes none; points accumulate over all
// of a player's heats. Ties break on name so the order is stable.
func computeLeaderboard(t *Tournament) []leaderRow {
	type agg struct{ points, played int }
	stats := make(map[string]*agg)

	// Seed every roster name so the board is complete even before someone has
	// scored a point.
	for _, name := range loadPlayerNames() {
		stats[name] = &agg{}
	}

	for _, heat := range t.Heats {
		if !heat.Played {
			continue
		}
		n := len(heat.Slots)
		for i, slot := range heat.Slots {
			name := slotName(t, slot)
			a := stats[name]
			if a == nil {
				a = &agg{}
				stats[name] = a
			}
			a.points += n - (i + 1) // slots are stored in finishing order
			a.played++
		}
	}

	champion := ""
	if gf, ok := t.Heats["GrandFinals"]; ok && gf.Played && len(gf.Slots) > 0 {
		champion = slotName(t, gf.Slots[0])
	}

	rows := make([]leaderRow, 0, len(stats))
	for name, a := range stats {
		rows = append(rows, leaderRow{
			Name:     name,
			Points:   a.points,
			Played:   a.played,
			Champion: name == champion,
		})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Points != rows[j].Points {
			return rows[i].Points > rows[j].Points
		}
		return rows[i].Name < rows[j].Name
	})
	for i := range rows {
		rows[i].Rank = i + 1
	}
	return rows
}
