// Command memsafe audits how AI agents write untrusted content into long-term memory.
package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/RamilRamil/memsafe-bench/internal/app"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	cli := app.CLI{Commands: app.NewCommands(), In: os.Stdin, Out: os.Stdout, Err: os.Stderr}
	code := cli.Main(ctx, os.Args[1:])
	stop()
	os.Exit(code)
}
