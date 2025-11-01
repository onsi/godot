package commands

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/onsi/godot/distributor"
	"github.com/onsi/godot/experiments"
	"github.com/onsi/godot/kvdb"
	"github.com/onsi/godot/population"
	"github.com/onsi/say"
)

const DEFAULT_DB = "./results/results.db"

func GenerateRunSuitesCommand() say.Command {
	fs := flag.NewFlagSet("", flag.ExitOnError)
	var force bool
	var forceDeltaStochastic bool
	var db string
	fs.BoolVar(&force, "force", false, "Set to forcibly rerun the simulation")
	fs.BoolVar(&forceDeltaStochastic, "force-delta-stochastic", false, "Set to forcibly rerun any populations that use the multinomial-delta-stochastic generation method")
	fs.StringVar(&db, "db", DEFAULT_DB, "The path to the results database")

	return say.Command{
		Name:        "run-suites",
		Description: "Run one or more predefined suites of waiting times simulations\nPass in suite names on the command line or 'all' to run all suites\nIf present, a workers.json file is used to spin up remote workers and control the number of local workers.  Otherwise a single local node is used",
		FlagSet:     fs,
		Run: func(suiteNames []string) {
			suites, err := pickExperimentSuites(suiteNames)
			say.ExitIfError("failed to pick experiment suites", err)

			kv, err := kvdb.NewKVLevelDB(db)
			say.ExitIfError("failed to open results database", err)
			defer kv.Close()

			specs := suites.PopulationSpecifications()
			work := []distributor.Work{}
			if force {
				for _, spec := range specs {
					work = append(work, distributor.Work{ExperimentName: spec.ExperimentName, Parameters: spec.PopulationParameters, Config: spec.PopulationRuntimeConfig})
				}
			} else {
				for _, spec := range specs {
					if spec.Force {
						work = append(work, distributor.Work{ExperimentName: spec.ExperimentName, Parameters: spec.PopulationParameters, Config: spec.PopulationRuntimeConfig})
						continue
					}
					if spec.PopulationParameters.GenerationMethod == population.GenerationMethodMultinomialDeltaStochastic && forceDeltaStochastic {
						work = append(work, distributor.Work{ExperimentName: spec.ExperimentName, Parameters: spec.PopulationParameters, Config: spec.PopulationRuntimeConfig})
						continue
					}
					header, err := kv.Get(spec.PopulationParameters.HeaderKey())
					if err != nil {
						work = append(work, distributor.Work{ExperimentName: spec.ExperimentName, Parameters: spec.PopulationParameters, Config: spec.PopulationRuntimeConfig})
						continue
					}
					p, err := population.UnmarshalPopulation(&population.MarshaledPopulation{Header: header})
					if err != nil {
						work = append(work, distributor.Work{ExperimentName: spec.ExperimentName, Parameters: spec.PopulationParameters, Config: spec.PopulationRuntimeConfig})
						continue
					}
					if p.HasMoreToRun(spec.PopulationRuntimeConfig) {
						full, err := kv.Get(spec.PopulationParameters.FullKey())
						var marshaledPopulation *population.MarshaledPopulation
						if err == nil {
							marshaledPopulation = &population.MarshaledPopulation{Header: header, Full: full}
						}
						work = append(work, distributor.Work{ExperimentName: spec.ExperimentName, Parameters: spec.PopulationParameters, Config: spec.PopulationRuntimeConfig, MarshaledPopulation: marshaledPopulation})
					}
				}
			}
			if len(work) == 0 {
				say.Pln("{{green}}Nothing to do{{/}}")
				return
			}
			if len(work) < len(specs) {
				say.Pln("{{coral}}Skipping %d populations that have already been completed{{/}}", len(specs)-len(work))
			}
			say.Pln("{{coral}}There are %d populations to run...{{/}}", len(work))

			ctx, cancel := context.WithCancel(context.Background())
			sigCh := make(chan os.Signal, 1)
			signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
			go func() {
				<-sigCh
				say.Pln("{{red}}Interrupted{{/}} - please wait while we save progress...")
				cancel()
			}()

			workers, err := distributor.SpinUpWorkers(ctx)
			if err != nil {
				say.Pln("{{red}}Failed to spin up workers{{/}}")
				cancel()
				return
			}

			infoSignalChan := make(chan os.Signal, 1)
			signal.Notify(infoSignalChan, syscall.Signal(0x1d)) //siginfo on mac, but we use the value to complie on linux without messing with build tags.

			go func() {
				for range infoSignalChan {
					workers.EmitStatus(ctx)
				}
			}()

			workers.Run(ctx, kv, work)
			workers.Shutdown()
		},
	}
}

func GenerateListSuitesCommand() say.Command {
	fs := flag.NewFlagSet("", flag.ExitOnError)
	var v bool
	fs.BoolVar(&v, "v", false, "Set to show the experiments in each suite")
	return say.Command{
		Name:        "list-suites",
		Description: "List the available suites",
		FlagSet:     fs,
		Run: func(_ []string) {
			for i, suite := range experiments.AllExperimentSuites {
				say.Plni(0, "{{bold}}%s{{/}}", suite.Name)
				say.Plni(0, "{{light-gray}}%s{{/}}", suite.Doc)
				if v {
					for _, experiment := range suite.Experiments {
						say.Plni(1, "%s", experiment.Name)
					}
				}
				if i < len(experiments.AllExperimentSuites)-1 {
					say.Pln("---")
				}
			}
		},
	}
}

func GenerateSuiteStatusCommand() say.Command {
	fs := flag.NewFlagSet("", flag.ExitOnError)
	var db string
	var verbose bool
	fs.StringVar(&db, "db", DEFAULT_DB, "The path to the results database")
	fs.BoolVar(&verbose, "v", false, "Set to show the keys and status for each experiment")

	return say.Command{
		Name:        "suite-status",
		Description: "Show the fraction of suites that have been computed",
		FlagSet:     fs,
		Run: func(suiteNames []string) {
			suites, err := pickExperimentSuites(suiteNames)
			say.ExitIfError("failed to pick experiment suites", err)

			kv, err := kvdb.NewKVLevelDB(db)
			say.ExitIfError("failed to open results database", err)
			defer kv.Close()

			for _, suite := range suites {
				totalMissing, totalCompleted, totalWithMoreWork, totalCompleteWithWinner, totalCompleteWithoutWinner := 0, 0, 0, 0, 0
				totalForce := 0
				totalCount := 0
				say.Plni(0, "{{bold}}%s{{/}}", suite.Name)
				say.Plni(0, "{{light-gray}}%s{{/}}", suite.Doc)
				for _, experiment := range suite.Experiments {
					if verbose {
						say.Plni(1, "%s", experiment.Name)
					}

					numMissing, numCompleted, numWithMoreWork, numCompleteWithWinner, numCompleteWithoutWinner := 0, 0, 0, 0, 0
					numForce := 0

					specs := experiment.PopulationSpecifications()
					numCount := len(specs)
					key := ""
					for i, spec := range specs {
						forceNotice := ""
						if spec.Force {
							numForce++
							forceNotice = "{{coral}}{{bold}}[🔄]{{/}}"
						}
						if i == 0 {
							key = spec.PopulationParameters.HeaderKey()
						}
						var p *population.Population
						ppKey := spec.PopulationParameters.HeaderKey()
						header, err := kv.Get(ppKey)
						if err != nil {
							numMissing++
							if verbose {
								say.Plni(2, "{{red}}[❌]{{/}}{{light-gray}}%s{{/}}", ppKey)
							}
							continue
						}
						p, err = population.UnmarshalPopulation(&population.MarshaledPopulation{Header: header})
						if err != nil {
							continue
						}
						if p.HasWinningGeneration() {
							numCompleteWithWinner++
							numCompleted++
							if verbose {
								say.Plni(2, forceNotice+"{{green}}{{bold}}[✅]{{/}} {{light-gray}}%s{{/}}", ppKey)
							}
						} else if p.HasMoreToRun(spec.PopulationRuntimeConfig) {
							numWithMoreWork++
							if verbose {
								say.Plni(2, forceNotice+"{{yellow}}{{bold}}[⏱️]{{/}} {{light-gray}}%s{{/}}", ppKey)
							}
						} else {
							numCompleteWithoutWinner++
							numCompleted++
							if verbose {
								say.Plni(2, forceNotice+"{{red}}{{bold}}[🔴]{{/}} {{light-gray}}%s{{/}}", ppKey)
							}
						}
						if verbose {
							p.Result.Emit(4, true)
						}
					}
					totalCount += numCount
					totalMissing += numMissing
					totalCompleted += numCompleted
					totalWithMoreWork += numWithMoreWork
					totalCompleteWithWinner += numCompleteWithWinner
					totalCompleteWithoutWinner += numCompleteWithoutWinner

					if numCompleted == numCount {
						if numCompleteWithoutWinner > 0 {
							say.Plni(1, "{{green}}%s: completed %d/%d {{/}} ({{green}}%d{{/}} have winners, {{coral}}%d{{/}} do not)", experiment.Name, numCompleted, numCount, numCompleteWithWinner, numCompleteWithoutWinner)
						} else {
							say.Plni(1, "{{green}}%s: completed %d/%d {{/}} ({{green}}%d{{/}} have winners)", experiment.Name, numCompleted, numCount, numCompleteWithWinner)
						}
					} else if numCompleted == 0 {
						say.Plni(1, "{{red}}%s: completed %d/%d{{/}}", experiment.Name, numCompleted, numCount)
					} else {
						if numCompleteWithoutWinner > 0 {
							say.Plni(1, "{{yellow}}%s: completed %d/%d{{/}} ({{green}}%d{{/}} have winners, {{coral}}%d{{/}} do not, {{yellow}}%d{{/}} have more work)", experiment.Name, numCompleted, numCount, numCompleteWithWinner, numCompleteWithoutWinner, numWithMoreWork)
						} else {
							say.Plni(1, "{{yellow}}%s: completed %d/%d{{/}} ({{green}}%d{{/}} have winners, {{yellow}}%d{{/}} have more work)", experiment.Name, numCompleted, numCount, numCompleteWithWinner, numWithMoreWork)
						}
					}
					if numForce > 0 {
						say.Plni(2, "{{coral}}%s:{{/}} will forcibly rerun {{coral}}%d{{/}}", experiment.Name, numForce)
					}
					say.Plni(2, "{{light-gray}}%s{{/}}", key)
				}
				if totalCompleted == totalCount && totalForce == 0 {
					say.Plni(1, "{{bold}}%s{{/}}: {{green}}%d/%d completed{{/}}", suite.Name, totalCompleted, totalCount)
				} else {
					say.Plni(1, "{{bold}}%s{{/}}: {{yellow}}%d/%d completed{{/}} | {{red}}%d (%.1f%%) remaining{{/}}", suite.Name, totalCompleted, totalCount, totalCount-totalCompleted, 100*float64(totalCount-totalCompleted)/float64(totalCount))
					if totalForce > 0 {
						say.Plni(2, "{{coral}}%s:{{/}} will forcibly rerun {{coral}}%d{{/}}", suite.Name, totalForce)
					}
				}
			}
		},
	}
}

func GenerateExportSuitesCommand() say.Command {
	fs := flag.NewFlagSet("", flag.ExitOnError)
	var db string
	fs.StringVar(&db, "db", DEFAULT_DB, "The path to the results database")
	return say.Command{
		Name:        "export-suites",
		Description: "Export the passed in suites into a format suitable for python analysis\nPass in suite names on the command line or 'all' to run all suites",
		FlagSet:     fs,
		Run: func(suiteNames []string) {
			suites, err := pickExperimentSuites(suiteNames)
			say.ExitIfError("failed to pick experiment suites", err)
			kv, err := kvdb.NewReadOnlyKVLevelDB(db)
			say.ExitIfError("failed to open results database", err)
			defer kv.Close()
			experiments.ExportForPython(kv, suites)
		},
	}
}

func GenerateListAllKeysCommand() say.Command {
	fs := flag.NewFlagSet("", flag.ExitOnError)
	var db string
	fs.StringVar(&db, "db", DEFAULT_DB, "The path to the results database")
	return say.Command{
		Name:        "list-all-keys",
		Description: "List all keys stored in the database",
		FlagSet:     fs,
		Run: func(_ []string) {
			kv, err := kvdb.NewReadOnlyKVLevelDB(db)
			say.ExitIfError("failed to open results database", err)
			defer kv.Close()
			keys := kv.AllKeys()
			for _, key := range keys {
				say.Pln(key)
			}
		},
	}
}

func GenerateDeleteSuiteCommand() say.Command {
	fs := flag.NewFlagSet("", flag.ExitOnError)
	var db string
	fs.StringVar(&db, "db", DEFAULT_DB, "The path to the results database")
	return say.Command{
		Name:        "delete-suite",
		Description: say.F("⛔️ {{bold}}{{red}}DANGER{{/}}{{light-gray}} Deletes all keys associated with the suite in the database"),
		FlagSet:     fs,
		Run: func(suiteNames []string) {
			suites, err := pickExperimentSuites(suiteNames)
			say.ExitIfError("failed to pick experiment suites", err)

			if len(suites) > 1 {
				say.ExitWith("no way am I deleting more than one suite...")
			}

			kv, err := kvdb.NewKVLevelDB(db)
			say.ExitIfError("failed to open results database", err)
			defer kv.Close()

			specs := suites.PopulationSpecifications()

			if !say.AskForBoolWithDefault(fmt.Sprintf("Are you sure you want to delete all %d keys associated with the suite: '%s'?", len(specs), suiteNames[0]), false) {
				say.ExitWith("aborting...")
			}

			say.Pln("{{red}}{{bold}}Deleting...{{/}}")

			for _, spec := range specs {
				say.Plni(1, spec.PopulationParameters.HeaderKey())
				kv.Delete(spec.PopulationParameters.HeaderKey())
				say.Plni(1, spec.PopulationParameters.FullKey())
				kv.Delete(spec.PopulationParameters.FullKey())
			}
		},
	}
}

func pickExperimentSuites(suiteNames []string) (experiments.ExperimentSuites, error) {
	suites := experiments.ExperimentSuites{}
	for _, suiteName := range suiteNames {
		if suiteName == "all" {
			suites = append(suites, experiments.AllExperimentSuites...)
		} else {
			suite := experiments.FindExperimentSuite(suiteName)
			if suite == nil {
				return nil, fmt.Errorf("unknown suite: %s", suiteName)
			}
			suites = append(suites, suite)
		}
	}
	if len(suites) == 0 {
		msg := say.Fi(0, "you must specify at least one suite:\n")
		msg += say.Fi(1, "all\n")
		for _, suite := range experiments.AllExperimentSuites {
			msg += say.Fi(1, suite.Name+"\n")
		}

		return nil, fmt.Errorf(msg)
	}
	return suites, nil
}
