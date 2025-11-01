package experiments

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/onsi/godot/kvdb"
	"github.com/onsi/godot/population"
	"github.com/onsi/godot/sequence"
	"github.com/onsi/say"
)

type PythonSuiteFormat struct {
	Name        string
	Experiments []PythonExperimentFormat
}

type PythonExperimentFormat struct {
	Name string
	population.PopulationParameters

	NumPopulations                   int
	Seed                             uint64
	NumCumulativeMutations           []int
	NumCumulativeDisallowedMutations []int
	NumCumulativeRecombinations      []int
	WinningGeneration                []int
	FirstWinnerGeneration            []int
	MaxGenerations                   int
	Luca                             [][]sequence.Sequence `json:",omitempty"`
	BindingSiteTargets               [][]sequence.Sequence `json:",omitempty"`

	// this one is tricky
	// len(StartingDistanceDistribution) = 1000 - that's one per simulation
	// len(StartingDistanceDistribution[i]) = NumRegulatoryRegions - each regulatory region has some distribution of starting distance
	// len(StartingDistanceDistribution[i][j]) = BindingSiteSize - a binding site can be 0 away, 1 away, 2 away, up to BindingSiteSize away
	// StartingDistanceDistribution[i][j][k] = the number of binding sites that are k away from the regulatory region j in simulation i
	StartingDistanceDistribution [][][]int

	RuntimePerMillionGenerations []float64 `json:",omitempty"`
}

func computeDistanceDistribution(s, sub sequence.Sequence) []int {
	out := []int{}

	numWithDistance := map[int]int{}
	var subI int
	for i := 0; i <= len(s)-len(sub); i++ {
		distance := 0
		for subI = 0; subI < len(sub); subI++ {
			if s[i+subI] != sub[subI] {
				distance += 1
			}
		}
		numWithDistance[distance] += 1
	}

	for d := 0; d <= len(sub); d++ {
		out = append(out, numWithDistance[d])
	}

	return out
}

func ExportForPython(kv kvdb.ReadOnlyKV, suites ExperimentSuites) {
	for _, suite := range suites {
		say.Pln("{{coral}}Exporting Suite: {{bold}}%s{{/}}", suite.Name)
		pythonSuite := PythonSuiteFormat{Name: suite.Name}
		for _, experiment := range suite.Experiments {
			pythonExperiment := PythonExperimentFormat{
				Name:           experiment.Name,
				NumPopulations: experiment.NumPopulations,
				Seed:           experiment.Seed,
				MaxGenerations: experiment.PopulationRuntimeConfig.MaxGenerations,

				PopulationParameters: experiment.PopulationParameters,
			}
			say.Pi(1, "Processing %s... ", experiment.Name)
			specifications := experiment.PopulationSpecifications()
			numMissing := 0
			for _, specification := range specifications {
				header, err := kv.Get(specification.PopulationParameters.HeaderKey())
				if err != nil {
					numMissing++
					continue
				}
				result, err := population.UnmarshalPopulation(&population.MarshaledPopulation{Header: header})
				if err != nil {
					say.Plni(1, "{{red}}{{bold}}Failed to unmarshal: {{/}}%s{{/}} {{red}}%s{{/}}", specification.PopulationParameters.HeaderKey(), err.Error())
					continue
				}

				pythonExperiment.NumCumulativeMutations = append(pythonExperiment.NumCumulativeMutations, result.NumCumulativeMutations)
				pythonExperiment.NumCumulativeDisallowedMutations = append(pythonExperiment.NumCumulativeDisallowedMutations, result.NumCumulativeDisallowedMutations)
				pythonExperiment.NumCumulativeRecombinations = append(pythonExperiment.NumCumulativeRecombinations, result.NumCumulativeRecombinations)
				pythonExperiment.WinningGeneration = append(pythonExperiment.WinningGeneration, result.WinningGeneration)
				pythonExperiment.FirstWinnerGeneration = append(pythonExperiment.FirstWinnerGeneration, result.FirstWinnerGeneration)

				distanceDistribution := [][]int{}
				for j := range result.BindingSiteTargets {
					distanceDistribution = append(distanceDistribution, computeDistanceDistribution(result.Luca[j], result.BindingSiteTargets[j]))
				}
				pythonExperiment.StartingDistanceDistribution = append(pythonExperiment.StartingDistanceDistribution, distanceDistribution)
				// pythonExperiment.Luca = append(pythonExperiment.Luca, result.Luca)
				// pythonExperiment.BindingSiteTargets = append(pythonExperiment.BindingSiteTargets, result.BindingSiteTargets)
				if result.Generation > 0 {
					runtimePerMillionGenerations := result.TimeElapsed.Seconds() / float64(result.Generation) * 1_000_000
					pythonExperiment.RuntimePerMillionGenerations = append(pythonExperiment.RuntimePerMillionGenerations, runtimePerMillionGenerations)
				} else {
					pythonExperiment.RuntimePerMillionGenerations = append(pythonExperiment.RuntimePerMillionGenerations, -1)
				}

			}

			if numMissing == experiment.NumPopulations {
				say.Pln("{{red}}Skipping %s - no data found{{/}}", suite.Name)
				say.Plni(1, "Key family: {{red}}%s{{/}}", experiment.PopulationParameters.Encode())
				continue
			}
			if numMissing > 0 {
				say.Pln("{{coral}}There were %d/%d populations missing{{/}}", numMissing, experiment.NumPopulations)
			}

			pythonSuite.Experiments = append(pythonSuite.Experiments, pythonExperiment)
			say.Pln("{{green}}Done{{/}}")
		}

		f, err := os.Create(fmt.Sprintf("./results/%s.json", suite.Name))
		if err != nil {
			say.Pln("")
			say.Plni(1, "{{red}}Failed to create file for %s: {{bold}}%s{{/}}", suite.Name, err.Error())
			continue
		}
		err = json.NewEncoder(f).Encode(pythonSuite)
		if err != nil {
			say.Pln("")
			say.Plni(1, "{{red}}Failed to save JSON for %s: {{bold}}%s{{/}}", suite.Name, err.Error())
			f.Close()
			continue
		}
		f.Close()
		say.Pln("{{green}}Done{{/}}")
	}
}
