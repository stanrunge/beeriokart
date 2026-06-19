package main

// Bracket layout: the display structure of the tournament.
//
// This is the single source of truth for *shape* — which heats exist, what
// they're called on screen, and how they group into rounds. bracket.go wires
// the actual feeder relationships; server.go reads this to render the columns.
// playOrder is derived from it so the two can never drift.

type heatRef struct {
	ID    string // internal key, must match the key in Tournament.Heats
	Title string // shown on screen
}

type column struct {
	Label string
	Heats []heatRef
}

type section struct {
	Label   string
	Columns []column
}

var bracketLayout = []section{
	{
		Label: "Winners Bracket",
		Columns: []column{
			{Label: "Quarterfinals", Heats: []heatRef{
				{"QuarterFinals-1", "Quarterfinal 1"},
				{"QuarterFinals-2", "Quarterfinal 2"},
				{"QuarterFinals-3", "Quarterfinal 3"},
				{"QuarterFinals-4", "Quarterfinal 4"},
			}},
			{Label: "Semifinals", Heats: []heatRef{
				{"SemiFinals-1", "Semifinal 1"},
				{"SemiFinals-2", "Semifinal 2"},
			}},
			{Label: "Winners Final", Heats: []heatRef{
				{"WinnersFinal", "Winners Final"},
			}},
		},
	},
	{
		Label: "Losers Bracket",
		Columns: []column{
			{Label: "Losers Round 1", Heats: []heatRef{
				{"Losers1-1", "Losers 1-1"},
				{"Losers1-2", "Losers 1-2"},
			}},
			{Label: "Losers Round 2", Heats: []heatRef{
				{"Losers2-1", "Losers 2-1"},
				{"Losers2-2", "Losers 2-2"},
			}},
			{Label: "Losers Round 3", Heats: []heatRef{
				{"Losers3", "Losers 3"},
			}},
			{Label: "Losers Final", Heats: []heatRef{
				{"LosersFinal", "Losers Final"},
			}},
		},
	},
	{
		Label: "Grand Finals",
		Columns: []column{
			{Label: "", Heats: []heatRef{
				{"GrandFinals", "Grand Finals"},
			}},
		},
	},
}

// playOrder is every heat ID in bracket order, derived from the layout so it
// stays in sync. Used for iterating heats and for save/load.
var playOrder = func() []string {
	var order []string
	for _, sec := range bracketLayout {
		for _, col := range sec.Columns {
			for _, h := range col.Heats {
				order = append(order, h.ID)
			}
		}
	}
	return order
}()
