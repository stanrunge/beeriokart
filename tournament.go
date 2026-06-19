package main

type Tournament struct {
	Heats map[string]*Heat
}

// started reports whether any heat has been played. Player names are locked
// once the tournament is underway, since recorded heats already reference them.
func (t *Tournament) started() bool {
	for _, h := range t.Heats {
		if h.Played {
			return true
		}
	}
	return false
}
