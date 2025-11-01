package commands

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/onsi/godot/distributor"
	"github.com/onsi/say"
)

func GenerateRouteCommand() say.Command {
	var pathToGodot string
	var port int
	var numServers int
	var drainTime time.Duration

	fs := flag.NewFlagSet("", flag.ExitOnError)
	fs.IntVar(&port, "port", 9000, "The port to listen on")
	fs.IntVar(&numServers, "num-servers", 1, "The number of servers to spin up")
	fs.StringVar(&pathToGodot, "path-to-godot", "./godot", "The path to the godot binary")
	fs.DurationVar(&drainTime, "drain-time", time.Second*2, "The time to wait for servers to drain before shutting down")

	return say.Command{
		Name:        "route",
		Description: "Run the godot router (used internally to spin up a single point of entry on a remote server)",
		FlagSet:     fs,
		Run: func(_ []string) {
			ctx, cancel := context.WithCancel(context.Background())
			sigCh := make(chan os.Signal, 1)
			signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
			go func() {
				<-sigCh
				cancel()
			}()

			say.Pln("{{yellow}}Starting router on port %d with drain-time %s{{/}}", port, drainTime)
			r := distributor.NewRouter(ctx, pathToGodot, port, numServers, drainTime)
			if err := r.Start(); err != distributor.ErrRouterClosed {
				say.Pln("{{red}}Router error on port %s: %v{{/}}", port, err)
			}
		},
	}
}
