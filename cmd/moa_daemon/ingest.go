package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"moa/client"
	"moa/core/home"
	"moa/core/providers/claude"
)

// runIngest forwards an agent hook/statusline payload to the daemon. It must
// never block or fail the agent: errors are swallowed and exit code is 0.
func runIngest(kind string, printStatus bool) int {
	payload, _ := io.ReadAll(io.LimitReader(os.Stdin, 8<<20))
	if printStatus {
		if line := claude.StatusLineText(payload); line != "" {
			fmt.Print(line)
		}
	}
	id := os.Getenv("MOA_SESSION_ID")
	if id == "" {
		return 0
	}
	info, err := client.Discover(home.Resolve().DaemonFile())
	if err != nil {
		return 0
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = client.Ingest(ctx, info, kind, id, payload)
	return 0
}
