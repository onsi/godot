package experiments

import (
	"fmt"
	"slices"

	"github.com/onsi/godot/population"
)

type ExperimentSuites []*ExperimentSuite

func (suites ExperimentSuites) PopulationSpecifications() []PopulationSpecification {
	out := []PopulationSpecification{}
	included := map[string]bool{}
	for _, suite := range suites {
		for _, experiment := range suite.Experiments {
			specs := experiment.PopulationSpecifications()
			for _, spec := range specs {
				if key := spec.Key(); !included[key] {
					out = append(out, spec)
					included[key] = true
				}
			}
		}
	}
	return out
}

func DeltaFirst(a *Experiment, b *Experiment) int {
	if a.PopulationParameters.GenerationMethod == population.GenerationMethodMultinomialDelta && b.PopulationParameters.GenerationMethod != population.GenerationMethodMultinomialDelta {
		return -1
	}
	if a.PopulationParameters.GenerationMethod != population.GenerationMethodMultinomialDelta && b.PopulationParameters.GenerationMethod == population.GenerationMethodMultinomialDelta {
		return 1
	}
	return 0
}

type ExperimentSuite struct {
	Name        string
	Doc         string
	Experiments []*Experiment
}

func (suite *ExperimentSuite) SortBy(fs ...func(a *Experiment, b *Experiment) int) *ExperimentSuite {
	slices.SortStableFunc(suite.Experiments, func(a, b *Experiment) int {
		for _, f := range fs {
			if delta := f(a, b); delta != 0 {
				return delta
			}
		}
		return 0
	})
	return suite
}

func (suite *ExperimentSuite) AddExperiment(options ...any) *Experiment {
	if len(options) == 1 {
		if e, ok := options[0].(*Experiment); ok {
			suite.Experiments = append(suite.Experiments, e)
			return e
		}
	}

	e := NewExperiment()
	for _, option := range options {
		switch o := option.(type) {
		case string:
			e.Name = o
		case population.PopulationParameters:
			e.PopulationParameters = o
		case population.PopulationRuntimeConfig:
			e.PopulationRuntimeConfig = o
		case int:
			e.NumPopulations = o
		case uint64:
			e.Seed = o
		}
	}

	suite.Experiments = append(suite.Experiments, e)
	return e
}

func (suite *ExperimentSuite) CloneAndAdd(experiment *Experiment, s string, o ...any) *Experiment {
	e := experiment.Clone().WithName(fmt.Sprintf(s, o...))
	suite.Experiments = append(suite.Experiments, e)
	return e
}

func (suite *ExperimentSuite) SKIPAddExperiment(options ...any) *Experiment {
	return &Experiment{}
}

func (suite *ExperimentSuite) SKIPCloneAndAdd(experiment *Experiment, s string, o ...any) *Experiment {
	return &Experiment{}
}

type Experiment struct {
	Name           string
	NumPopulations int
	Seed           uint64
	Force          bool

	PopulationParameters    population.PopulationParameters
	PopulationRuntimeConfig population.PopulationRuntimeConfig
}

func NewExperiment() *Experiment {
	return &Experiment{
		Name:           "",
		NumPopulations: 1000,
		Seed:           17,
		Force:          false,
		PopulationParameters: population.DefaultPopulationParameters().
			WithPopulationSize(10_000).
			WithWinningThreshold(10_000).
			WithAllowBindingSiteInInitialSequence(true),
		PopulationRuntimeConfig: population.DefaultPopulationRuntimeConfig(),
	}
}

func (e *Experiment) Clone() *Experiment {
	return &Experiment{
		Name:                    e.Name,
		NumPopulations:          e.NumPopulations,
		Seed:                    e.Seed,
		Force:                   e.Force,
		PopulationParameters:    e.PopulationParameters,
		PopulationRuntimeConfig: e.PopulationRuntimeConfig,
	}
}

// Experiment
func (e *Experiment) WithName(name string) *Experiment {
	e.Name = name
	return e
}

func (e *Experiment) WithNumPopulations(numPopulations int) *Experiment {
	e.NumPopulations = numPopulations
	return e
}

func (e *Experiment) WithSeed(seed uint64) *Experiment {
	e.Seed = seed
	return e
}

func (e *Experiment) ForceRerun() *Experiment {
	e.Force = true
	return e
}

// PopulationParameters
func (e *Experiment) WithDiploidPopulation() *Experiment {
	e.PopulationParameters = e.PopulationParameters.WithDiploidPopulation()
	return e
}

func (e *Experiment) WithDiploidBoolean(diploid bool) *Experiment {
	e.PopulationParameters = e.PopulationParameters.WithDiploidBoolean(diploid)
	return e
}

func (e *Experiment) WithGenerationMethod(method population.GenerationMethod) *Experiment {
	e.PopulationParameters = e.PopulationParameters.WithGenerationMethod(method)
	return e
}

func (e *Experiment) WithGenerationsToApplyDeltaCorrection(value int) *Experiment {
	e.PopulationParameters = e.PopulationParameters.WithGenerationsToApplyDeltaCorrection(value)
	return e
}

func (e *Experiment) WithAllowBindingSiteInInitialSequence(value bool) *Experiment {
	e.PopulationParameters = e.PopulationParameters.WithAllowBindingSiteInInitialSequence(value)
	return e
}

func (e *Experiment) WithMutationRate(value float64) *Experiment {
	e.PopulationParameters = e.PopulationParameters.WithMutationRate(value)
	return e
}

func (e *Experiment) WithDiploidRecombinationRate(value float64) *Experiment {
	e.PopulationParameters = e.PopulationParameters.WithDiploidRecombinationRate(value)
	return e
}

func (e *Experiment) WithDiploidRecombinationStochasticity(value population.DiploidRecombinationStochasticityType) *Experiment {
	e.PopulationParameters = e.PopulationParameters.WithDiploidRecombinationStochasticity(value)
	return e
}

func (e *Experiment) WithDiploidExpression(diploidExpression population.DiploidExpression) *Experiment {
	e.PopulationParameters = e.PopulationParameters.WithDiploidExpression(diploidExpression)
	return e
}

func (e *Experiment) WithPopulationSize(value int) *Experiment {
	e.PopulationParameters = e.PopulationParameters.WithPopulationSize(value)
	e.PopulationParameters = e.PopulationParameters.WithWinningThreshold(value)
	return e
}

func (e *Experiment) WithNumRegulatoryRegions(value int) *Experiment {
	e.PopulationParameters = e.PopulationParameters.WithNumRegulatoryRegions(value)
	return e
}

func (e *Experiment) WithRegulatoryRegionSize(value int) *Experiment {
	e.PopulationParameters = e.PopulationParameters.WithRegulatoryRegionSize(value)
	return e
}

func (e *Experiment) WithBindingSiteSize(value int) *Experiment {
	e.PopulationParameters = e.PopulationParameters.WithBindingSiteSize(value)
	return e
}

func (e *Experiment) WithBaseFitnessLevel(value int) *Experiment {
	e.PopulationParameters = e.PopulationParameters.WithBaseFitnessLevel(value)
	return e
}

func (e *Experiment) WithFitnessGainPerRegulatoryRegion(value int) *Experiment {
	e.PopulationParameters = e.PopulationParameters.WithFitnessGainPerRegulatoryRegion(value)
	return e
}

func (e *Experiment) WithMultiplicativeFitnessGain(value float64) *Experiment {
	e.PopulationParameters = e.PopulationParameters.WithMultiplicativeFitnessGain(value)
	return e
}

func (e *Experiment) WithNecessaryCoordinationFitnessGain(value float64) *Experiment {
	e.PopulationParameters = e.PopulationParameters.WithNecessaryCoordinationFitnessGain(value)
	return e
}

func (e *Experiment) WithWinningThreshold(value int) *Experiment {
	panic("don't set WinningThreshold - we enforce that the winning threshold matches the population size")
}

func (e *Experiment) WithDisallowBackMutations(value bool) *Experiment {
	e.PopulationParameters = e.PopulationParameters.WithDisallowBackMutations(value)
	return e
}

func (e *Experiment) WithRequireFixedOrder(value bool) *Experiment {
	e.PopulationParameters = e.PopulationParameters.WithRequireFixedOrder(value)
	return e
}

// PopulationRuntimeConfig
func (e *Experiment) WithMaxGenerations(value int) *Experiment {
	e.PopulationRuntimeConfig = e.PopulationRuntimeConfig.WithMaxGenerations(value)
	return e
}

func (e *Experiment) WithVerbose(value bool) *Experiment {
	e.PopulationRuntimeConfig = e.PopulationRuntimeConfig.WithVerbose(value)
	return e
}

func (experiment *Experiment) PopulationSpecifications() []PopulationSpecification {
	out := []PopulationSpecification{}
	for i := 0; i < experiment.NumPopulations; i++ {
		params := experiment.PopulationParameters
		params.Seed = experiment.Seed + uint64(i)
		out = append(out, PopulationSpecification{
			ExperimentName:          experiment.Name,
			PopulationParameters:    params,
			PopulationRuntimeConfig: experiment.PopulationRuntimeConfig,
			Force:                   experiment.Force,
		})
	}
	return out
}

type PopulationSpecification struct {
	ExperimentName string
	population.PopulationParameters
	population.PopulationRuntimeConfig
	Force bool
}

func (spec PopulationSpecification) Key() string {
	return spec.PopulationParameters.Encode() + spec.PopulationRuntimeConfig.Encode()
}
