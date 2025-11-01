package commands

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"runtime/pprof"
	"strings"
	"syscall"

	"github.com/onsi/godot/population"
	"github.com/onsi/say"
)

func GenerateRunCommand() say.Command {
	fs := flag.NewFlagSet("", flag.ExitOnError)
	params := population.DefaultPopulationParameters()
	config := population.DefaultPopulationRuntimeConfig()
	profile := false
	key := ""
	diploidRecombinatoinStochasticity := "none"

	fs.BoolVar(&profile, "profile", profile, "Set to generate a cpu profile")

	fs.Uint64Var(&params.Seed, "seed", params.Seed, "The random seed for this run - if not specified, the current time will be used")
	fs.BoolVar(&params.DiploidPopulation, "diploid", params.DiploidPopulation, "Set to enable diploid population")
	fs.StringVar((*string)(&params.GenerationMethod), "generation-method", string(params.GenerationMethod), "The method to use for producting the next generation.  One of: multinomial-delta, multinomial-sampling")
	fs.IntVar(&params.GenerationsToApplyDeltaCorrection, "delta-correction-generations", params.GenerationsToApplyDeltaCorrection, "Apply the delta correction every N generations (set to 0 to disable the correction)")

	fs.Float64Var(&params.MutationRate, "mutation-rate", params.MutationRate, "Mutation rate")
	fs.Float64Var(&params.DiploidRecombinationRate, "diploid-recombination-rate", params.DiploidRecombinationRate, "Diploid recombination rate")
	fs.StringVar(&diploidRecombinatoinStochasticity, "diploid-recombination-stochasticity", diploidRecombinatoinStochasticity, "Diploid recombination stochasticity (one of 'none', 'full', and 'anchored)")
	fs.StringVar((*string)(&params.DiploidExpression), "diploid-expression", string(params.DiploidExpression), "Diploid expression (one of 'dominant' (the default), 'recessive', and 'multiplicative recessive')")
	fs.IntVar(&params.PopulationSize, "population-size", params.PopulationSize, "Population size")
	fs.IntVar(&params.NumRegulatoryRegions, "num-regulatory-regions", params.NumRegulatoryRegions, "Number of regulatory regions")
	fs.IntVar(&params.RegulatoryRegionSize, "regulatory-region-size", params.RegulatoryRegionSize, "Size of regulatory regions")
	fs.IntVar(&params.BindingSiteSize, "binding-site-size", params.BindingSiteSize, "Size of binding sites")
	fs.IntVar(&params.BaseFitnessLevel, "base-fitness-level", params.BaseFitnessLevel, "Base fitness level")
	fs.IntVar(&params.FitnessGainPerRegulatoryRegion, "fitness-gain-per-regulatory-region", params.FitnessGainPerRegulatoryRegion, "Fitness gain per regulatory region")
	fs.Float64Var(&params.MultiplicativeFitnessGain, "multiplicative-fitness-gain", params.MultiplicativeFitnessGain, "Multiplicative fitness gain per regulatory region.  Set to a non-zero value to enable multiplicative fitness computation")
	fs.Float64Var(&params.NecessaryCoordinationFitnessGain, "necessary-coordination-fitness-gain", params.MultiplicativeFitnessGain, "Necessary-Coordination fitness gain.  Set to a non-zero value to enable Necessary-Coordination fitness computation")
	fs.IntVar(&params.WinningThreshold, "winning-threshold", params.WinningThreshold, "Winning threshold")
	fs.IntVar(&config.MaxGenerations, "max-generations", config.MaxGenerations, "Maximum number of generations to run")
	fs.BoolVar(&params.DisallowBackMutations, "disallow-back-mutations", params.DisallowBackMutations, "Disallow back-mutations")
	fs.BoolVar(&params.AllowBindingSiteInInitialSequence, "allow-binding-site-in-initial-sequence", params.AllowBindingSiteInInitialSequence, "Allow binding site in initial sequence")
	fs.BoolVar(&params.RequireFixedOrder, "require-fixed-order", params.RequireFixedOrder, "Require fixed order of appearance of binding sites")
	fs.StringVar(&key, "key", key, "Alternatively, provide a key to decode into population parameters")

	return say.Command{
		Name:        "run",
		Description: "Run a single waiting times simulation for a given population configuration",
		FlagSet:     fs,
		Run: func(_ []string) {
			var err error
			if key != "" {
				params, err = population.DecodePopulationParameters(key)
				say.ExitIfError("failed to decode key", err)
			}
			switch strings.ToLower(diploidRecombinatoinStochasticity) {
			case "none":
				params.DiploidRecombinationStochasticity = population.DiploidRecombinationStochasticityNone
			case "full":
				params.DiploidRecombinationStochasticity = population.DiploidRecombinationStochasticityFull
			case "anchored":
				params.DiploidRecombinationStochasticity = population.DiploidRecombinationStochasticityAnchored
			default:
				say.ExitWith("invalid diploid-recombination-stochasticity, must be none, full, or anchored")
			}
			err = params.Validate()
			say.ExitIfError("invalid configuration:", err)

			if profile {
				f, err := os.Create("godot.cpu.profile")
				say.ExitIfError("filed to make cpu profile", err)
				defer f.Close()
				pprof.StartCPUProfile(f)
				defer pprof.StopCPUProfile()

				c := make(chan os.Signal, 1)
				signal.Notify(c, os.Interrupt, syscall.SIGTERM)
				go func() {
					<-c
					pprof.StopCPUProfile()
					f.Close()
					os.Exit(1)
				}()
			}

			infoSignalChan := make(chan os.Signal, 1)
			signal.Notify(infoSignalChan, syscall.Signal(0x1d)) //siginfo on mac, but we use the value to complie on linux without messing with build tags.
			statusRequestChan := make(chan chan<- population.PopulationStatus)
			go func() {
				for range infoSignalChan {
					resultChan := make(chan population.PopulationStatus)
					statusRequestChan <- resultChan
					result := <-resultChan
					result.Emit(0, false)
				}
			}()

			if params.MultiplicativeFitnessGain != 0 {
				params = params.WithMultiplicativeFitnessGain(params.MultiplicativeFitnessGain)
			}
			if params.NecessaryCoordinationFitnessGain != 0 {
				params = params.WithNecessaryCoordinationFitnessGain(params.NecessaryCoordinationFitnessGain)
			}

			config.Verbose = true
			p := population.NewPopulation(params)
			p.Run(context.Background(), statusRequestChan, config) // we're not saving any state so no need to intercept interrupts
			p.Emit(0, true)
		},
	}
}
