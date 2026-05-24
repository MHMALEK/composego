// Minimal example: bring up a compose stack, tail its logs for 10s,
// then tear it down. Run from the directory containing a compose file:
//
//	go run github.com/MHMALEK/composego/examples/basic
package main

import (
	"context"
	"log"
	"time"

	"github.com/MHMALEK/composego"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	if err := composego.Up(ctx, composego.UpOpts{
		Detached: true,
		Build:    true,
	}); err != nil {
		log.Fatalf("up: %v", err)
	}

	logsCtx, logsCancel := context.WithTimeout(ctx, 10*time.Second)
	defer logsCancel()
	_ = composego.Logs(logsCtx, composego.LogsOpts{
		Follow:     true,
		Timestamps: true,
		Tail:       50,
	})

	if err := composego.Down(ctx, composego.DownOpts{
		Volumes:       true,
		RemoveOrphans: true,
	}); err != nil {
		log.Fatalf("down: %v", err)
	}
}
