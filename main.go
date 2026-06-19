package main

import (
	"fmt"
	"os"
)

func main() {
	t := NewTournament(loadPlayerNames())
	if err := t.validateLayout(); err != nil {
		fmt.Println("bracket misconfigured:", err)
		os.Exit(1)
	}
	if err := t.load(); err != nil {
		fmt.Println("warning: could not load state:", err)
	}

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	if err := runServer(t, addr); err != nil {
		fmt.Println("server error:", err)
		os.Exit(1)
	}
}
