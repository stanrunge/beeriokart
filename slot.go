package main

type Slot interface {
	isSlot()
}

func (SeedSlot) isSlot()      {}
func (AdvancingSlot) isSlot() {}

type SeedSlot struct {
	PlayerName string
}

type AdvancingSlot struct {
	FromHeat string
	Place    int
}
