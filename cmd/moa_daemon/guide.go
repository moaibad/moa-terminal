package main

import (
	"fmt"
	"os"
)

// runGuide prints moa's agent kit: the instructions claude and opencode
// get at launch, and what agy's plugin rule tells it to read. One text,
// rendered from the same catalogue, so the three never differ.
func runGuide(args []string) int {
	if len(args) > 0 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Println("Usage: moa_daemon guide\n\nPrints what moa lets an agent in one of its tabs do, as the agent reads it.")
		return 0
	}
	exe, _ := os.Executable()
	fmt.Print(agentKit().Instructions(exe))
	return 0
}
