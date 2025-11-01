package commands

import (
	"context"
	"flag"
	"net/http"
	"os"
	"os/signal"
	"runtime/pprof"
	"syscall"
	"time"

	"github.com/onsi/godot/distributor"
	"github.com/onsi/say"
)

func GenerateServeCommand() say.Command {
	var port string
	var profile bool
	var drainTime time.Duration

	fs := flag.NewFlagSet("", flag.ExitOnError)
	fs.StringVar(&port, "port", "8080", "The port to listen on")
	fs.BoolVar(&profile, "profile", false, "Set to enable profiling")
	fs.DurationVar(&drainTime, "drain-time", time.Second*2, "The time to wait for servers to drain before shutting down")

	return say.Command{
		Name:        "serve",
		Description: "Run the godot server (used internally)",
		FlagSet:     fs,
		Run: func(_ []string) {
			if profile {
				f, err := os.Create("godot." + port + ".cpu.profile")
				say.ExitIfError("filed to make cpu profile", err)
				defer f.Close()
				pprof.StartCPUProfile(f)
				defer pprof.StopCPUProfile()
			}

			ctx, cancel := context.WithCancel(context.Background())
			sigCh := make(chan os.Signal, 1)
			signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
			go func() {
				<-sigCh
				cancel()
			}()

			say.Pln("{{yellow}}Starting server on port %s with drain-time %s{{/}}", port, drainTime)
			worker := distributor.NewWorker(ctx, port, drainTime)
			if err := worker.Start(); err != nil && err != http.ErrServerClosed {
				say.Pln("{{red}}Server error on port %s: %v{{/}}", port, err)
			}
		},
	}
}
