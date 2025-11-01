package experiments

import (
	"fmt"
	"strings"

	"github.com/onsi/godot/population"
)

var AllExperimentSuites = ExperimentSuites{}

func AddExperimentSuite(name string, doc ...string) *ExperimentSuite {
	suite := &ExperimentSuite{Name: name, Doc: strings.Join(doc, "\n")}
	AllExperimentSuites = append(AllExperimentSuites, suite)
	return suite
}

func FindExperimentSuite(name string) *ExperimentSuite {
	for _, suite := range AllExperimentSuites {
		if suite.Name == name {
			return suite
		}
	}
	return nil
}

func init() {
	AddDeltaEvaluation()
	AddSecIIA()
	AddSecIIB()
	AddSecIIC()
	AddSecIIIA()
	AddSecIIIB()
	AddSecIIIC()
	AddSecIVA()
	AddSecIVB()
	AddSecIVC()
}

func AddDeltaEvaluation() {
	suite := AddExperimentSuite("delta-evaluation",
		"Explore the affects of ∆G on waiting times")
	base := NewExperiment().
		WithNumRegulatoryRegions(1).
		WithBaseFitnessLevel(100).
		WithFitnessGainPerRegulatoryRegion(1).
		WithBindingSiteSize(7).WithDisallowBackMutations(false).WithRequireFixedOrder(false).WithNumPopulations(10_000)

	suite.CloneAndAdd(base, "delta-evaluation - MS").WithGenerationMethod(population.GenerationMethodMultinomialSampling)
	suite.CloneAndAdd(base, "delta-evaluation - ∆S").WithGenerationMethod(population.GenerationMethodMultinomialDeltaStochastic)

	type SelectionConfiguration struct {
		Regime         string
		Base           int
		Gain           int
		NumPopulations int
	}

	selectionConfigurations := []SelectionConfiguration{
		{"1e-4", 1e4, 1, 100},
		{"1e-2", 1e2, 1, 10_000},
		{"1e0", 1, 1, 10_000},
	}

	base = NewExperiment().
		WithNumRegulatoryRegions(1).
		WithBindingSiteSize(7).WithDisallowBackMutations(false).WithRequireFixedOrder(false).WithNumPopulations(10_000).
		WithMaxGenerations(5_000_000_000)

	for _, config := range selectionConfigurations {
		configured := base.Clone().
			WithBaseFitnessLevel(config.Base).
			WithFitnessGainPerRegulatoryRegion(config.Gain)

		suite.CloneAndAdd(configured, "delta-evaluation - %s - ∆S", config.Regime).
			WithGenerationMethod(population.GenerationMethodMultinomialDeltaStochastic).
			WithNumPopulations(config.NumPopulations)

		suite.CloneAndAdd(configured, "delta-evaluation - %s - ∆", config.Regime).
			WithGenerationMethod(population.GenerationMethodMultinomialDelta).
			WithGenerationsToApplyDeltaCorrection(0).
			WithNumPopulations(config.NumPopulations)

		suite.CloneAndAdd(configured, "delta-evaluation - %s - MS", config.Regime).
			WithGenerationMethod(population.GenerationMethodMultinomialSampling).
			WithNumPopulations(config.NumPopulations)
	}

	type GammaOConfiguration struct {
		Regime                string
		DisallowBackMutations bool
		RequireFixedOrder     bool
	}

	gammaOConfigurations := []GammaOConfiguration{
		{"ɣ1 - OA", false, false},
		{"ɣ1 - OF", false, true},
		{"ɣ0 - OA", true, false},
		{"ɣ0 - OF", true, true},
	}

	type Configuration struct {
		BindingSiteSize      int
		NumRegulatoryRegions int
		NumPopulations       int
		Method               population.GenerationMethod
	}

	configurations := []Configuration{
		{7, 3, 1_000, population.GenerationMethodMultinomialDelta},
		{7, 3, 1_000, population.GenerationMethodMultinomialSampling},
		{7, 3, 1_000, population.GenerationMethodMultinomialDeltaStochastic},
	}

	for _, s := range []float64{1.1, 2.0} {
		base = NewExperiment().
			WithMaxGenerations(5_000_000_000).
			WithMultiplicativeFitnessGain(s)

		for _, configuration := range configurations {
			var method string
			configured := base.Clone().
				WithBindingSiteSize(configuration.BindingSiteSize).
				WithNumRegulatoryRegions(configuration.NumRegulatoryRegions).
				WithNumPopulations(configuration.NumPopulations)
			switch configuration.Method {
			case population.GenerationMethodMultinomialDelta:
				configured = configured.WithGenerationMethod(population.GenerationMethodMultinomialDelta).
					WithGenerationsToApplyDeltaCorrection(0)
				method = "∆"
			case population.GenerationMethodMultinomialDeltaStochastic:
				configured = configured.WithGenerationMethod(population.GenerationMethodMultinomialDeltaStochastic)
				method = "∆S"
			case population.GenerationMethodMultinomialSampling:
				configured = configured.WithGenerationMethod(population.GenerationMethodMultinomialSampling)
				method = "MS"
			}
			for _, gammaOConfiguration := range gammaOConfigurations {
				suite.CloneAndAdd(configured,
					"delta-evaluation - %s - m%d - %.1f - %s",
					gammaOConfiguration.Regime,
					configuration.NumRegulatoryRegions,
					s,
					method).
					WithDisallowBackMutations(gammaOConfiguration.DisallowBackMutations).
					WithRequireFixedOrder(gammaOConfiguration.RequireFixedOrder)
			}
		}
	}
}

func AddSecIIA() {
	suite := AddExperimentSuite("sec-II-A",
		"Neutral evolution with m=1 and W=6",
		"We compare the performance and behavior of Multinomial Sampling and Multinomial Delta")

	base := NewExperiment().
		WithNumRegulatoryRegions(1).
		WithFitnessGainPerRegulatoryRegion(0).
		WithBindingSiteSize(6)

	// Multinomial Sampling is slow - so we use smaller populations and lower max generations
	suite.CloneAndAdd(base, "II-A - Neutral - Multinomial Sampling").
		WithGenerationMethod(population.GenerationMethodMultinomialSampling).
		WithMaxGenerations(500_000_000).
		WithNumPopulations(100)

	// Delta Correction is faster - so we use larger populations and higher max generations
	for _, deltaCorrection := range []int{200, 1_000, 10_000} {
		suite.CloneAndAdd(base, "II-A - Neutral - ∆%d", deltaCorrection).
			WithGenerationMethod(population.GenerationMethodMultinomialDelta).
			WithGenerationsToApplyDeltaCorrection(deltaCorrection).
			WithMaxGenerations(5_000_000_000).
			WithNumPopulations(10_000)
	}
	suite.CloneAndAdd(base, "II-A - Neutral - ∆S").
		WithGenerationMethod(population.GenerationMethodMultinomialDeltaStochastic).
		WithMaxGenerations(5_000_000_000).
		WithNumPopulations(10_000)
}

func AddSecIIB() {
	suite := AddExperimentSuite("sec-II-B",
		"Evolution in various selection regimes for m=1 and W=6",
		"We explore different degrees of selection strength for Multinomial Delta with a handful of Multinomial Sampling checks along the way")

	NumDeltaPopulations := 10_000

	type SelectionConfiguration struct {
		Regime                               string
		Base                                 int
		Gain                                 int
		NumPopulationsForMultinomialSampling int
		NumPopulationsForDelta200            int
	}
	selectionConfigurations := []SelectionConfiguration{
		{"1e-6", 1e6, 1, 0, 0},
		{"1e-5", 1e5, 1, 0, 0},
		{"1e-4", 1e4, 1, 0, 0},
		{"1e-3", 1e3, 1, 0, 0},
		{"1e-2", 1e2, 1, NumDeltaPopulations, NumDeltaPopulations},
		{"1e-1", 1e1, 1, NumDeltaPopulations, NumDeltaPopulations},
		{"1e0", 1, 1, NumDeltaPopulations, NumDeltaPopulations},
	}

	base := NewExperiment().
		WithNumRegulatoryRegions(1).
		WithBindingSiteSize(6).
		WithMaxGenerations(5_000_000_000)

	for _, config := range selectionConfigurations {
		configured := base.Clone().
			WithBaseFitnessLevel(config.Base).
			WithFitnessGainPerRegulatoryRegion(config.Gain)

		suite.CloneAndAdd(configured, "II-B - %s - ∆1000", config.Regime).
			WithGenerationMethod(population.GenerationMethodMultinomialDelta).
			WithGenerationsToApplyDeltaCorrection(1_000).
			WithNumPopulations(NumDeltaPopulations)

		suite.CloneAndAdd(configured, "II-B - %s - ∆10000", config.Regime).
			WithGenerationMethod(population.GenerationMethodMultinomialDelta).
			WithGenerationsToApplyDeltaCorrection(10_000).
			WithNumPopulations(NumDeltaPopulations)

		suite.CloneAndAdd(configured, "II-B - %s - ∆S", config.Regime).
			WithGenerationMethod(population.GenerationMethodMultinomialDeltaStochastic).
			WithNumPopulations(NumDeltaPopulations)

		if config.NumPopulationsForMultinomialSampling > 0 {
			suite.CloneAndAdd(configured, "II-B - %s - Multinomial Sampling", config.Regime).
				WithGenerationMethod(population.GenerationMethodMultinomialSampling).
				WithNumPopulations(config.NumPopulationsForMultinomialSampling)
		}

		if config.NumPopulationsForDelta200 > 0 {
			suite.CloneAndAdd(configured, "II-B - %s - ∆200", config.Regime).
				WithGenerationMethod(population.GenerationMethodMultinomialDelta).
				WithGenerationsToApplyDeltaCorrection(200).
				WithNumPopulations(config.NumPopulationsForDelta200)
		}

	}
}

func AddSecIIC() {
	suite := AddExperimentSuite("sec-II-C",
		"Evolution in various selection regimes for m=1 and varying W ∈ {6, 7, 8, 9}",
		"We explore the impact on waiting times of various binding site sizes")

	type SelectionConfiguration struct {
		Regime string
		Base   int
		Gain   int
	}
	type BindingSiteConfiguration struct {
		BindingSiteSize int
		NumPopulations  int
	}
	selectionConfigurations := []SelectionConfiguration{
		{"Neutral", 1, 0},
		{"1e-6", 1e6, 1},
		{"1e-5", 1e5, 1},
		{"1e-4", 1e4, 1},
		{"1e-3", 1e3, 1},
		{"1e-2", 1e2, 1},
		{"1e-1", 1e1, 1},
		{"1e0", 1, 1},
	}
	bindingSiteConfigurations := []BindingSiteConfiguration{
		{6, 10_000},
		{7, 4_000},
		{8, 2_000},
		{9, 1_000},
	}

	for _, method := range []population.GenerationMethod{population.GenerationMethodMultinomialDelta, population.GenerationMethodMultinomialDeltaStochastic} {
		base := NewExperiment().
			WithNumRegulatoryRegions(1).
			WithGenerationMethod(method).
			WithMaxGenerations(5_000_000_000)

		methodName := "∆S"

		if method == population.GenerationMethodMultinomialDelta {
			base = base.WithGenerationsToApplyDeltaCorrection(1_000)
			methodName = "∆1000"
		}

		for _, bindingSiteConfiguration := range bindingSiteConfigurations {
			bindingSiteConfigured := base.Clone().
				WithBindingSiteSize(bindingSiteConfiguration.BindingSiteSize).
				WithNumPopulations(bindingSiteConfiguration.NumPopulations)
			for _, selectionConfiguration := range selectionConfigurations {
				suite.CloneAndAdd(bindingSiteConfigured,
					"II-C - %s - W%d - %s", selectionConfiguration.Regime, bindingSiteConfiguration.BindingSiteSize, methodName).
					WithBaseFitnessLevel(selectionConfiguration.Base).
					WithFitnessGainPerRegulatoryRegion(selectionConfiguration.Gain)
			}
		}
	}
}

func AddSecIIIA() {
	suite := AddExperimentSuite("sec-III-A",
		"Neutral evolution with multiple binding sites m ∈ {1,2,3,4}",
		"and varying back-mutation and fixed-order constraints",
		"We explore the impact on waiting times of various numbers of binding sites")

	type GammaOConfiguration struct {
		Regime                string
		DisallowBackMutations bool
		RequireFixedOrder     bool
	}

	gammaOConfigurations := []GammaOConfiguration{
		{"ɣ1 - OA", false, false},
		{"ɣ1 - OF", false, true},
		{"ɣ0 - OA", true, false},
		{"ɣ0 - OF", true, true},
	}

	type Configuration struct {
		BindingSiteSize      int
		NumRegulatoryRegions int
		NumPopulations       int
	}

	configurations := []Configuration{
		{6, 2, 5_000},
		{7, 2, 2_000},
		{8, 2, 500},

		{6, 3, 1_000},
		{7, 3, 500},
		{8, 3, 200},

		{6, 4, 500},
		{7, 4, 200},
	}

	for _, method := range []population.GenerationMethod{population.GenerationMethodMultinomialDelta, population.GenerationMethodMultinomialDeltaStochastic} {
		base := NewExperiment().
			WithNumRegulatoryRegions(1).
			WithGenerationMethod(method).
			WithBaseFitnessLevel(1).
			WithFitnessGainPerRegulatoryRegion(0).
			WithMaxGenerations(5_000_000_000)

		methodName := "∆S"

		if method == population.GenerationMethodMultinomialDelta {
			base = base.WithGenerationsToApplyDeltaCorrection(1_000)
			methodName = "∆1000"
		}

		for _, configuration := range configurations {
			configured := base.Clone().
				WithBindingSiteSize(configuration.BindingSiteSize).
				WithNumRegulatoryRegions(configuration.NumRegulatoryRegions).
				WithNumPopulations(configuration.NumPopulations)

			for _, gammaOConfiguration := range gammaOConfigurations {
				suite.CloneAndAdd(configured,
					"III-A - %s - W%d - m%d - %s",
					gammaOConfiguration.Regime,
					configuration.BindingSiteSize,
					configuration.NumRegulatoryRegions,
					methodName).
					WithDisallowBackMutations(gammaOConfiguration.DisallowBackMutations).
					WithRequireFixedOrder(gammaOConfiguration.RequireFixedOrder)
			}
		}
	}
}

func AddSecIIIB() {
	suite := AddExperimentSuite("sec-III-B",
		"Evolution with multiplicative selection with multiple binding sites m ∈ {1,2,3,4}",
		"and varying back-mutation and fixed-order constraints and binding-site sizes",
		"We now add selection to multiple binding sites")

	type GammaOConfiguration struct {
		Regime                string
		DisallowBackMutations bool
		RequireFixedOrder     bool
	}

	gammaOConfigurations := []GammaOConfiguration{
		{"ɣ1 - OA", false, false},
		{"ɣ1 - OF", false, true},
		{"ɣ0 - OA", true, false},
		{"ɣ0 - OF", true, true},
	}

	MultiplicativeSelectionFactors := []float64{1.001, 1.01, 1.1, 2}

	type Configuration struct {
		BindingSiteSize      int
		NumRegulatoryRegions int
		NumPopulations       int
		Method               population.GenerationMethod
	}

	configurations := []Configuration{
		{6, 2, 5_000, population.GenerationMethodMultinomialDelta},
		{7, 2, 1_000, population.GenerationMethodMultinomialDelta},
		{8, 2, 1_000, population.GenerationMethodMultinomialDelta},

		{6, 3, 5_000, population.GenerationMethodMultinomialDelta},
		{7, 3, 1_000, population.GenerationMethodMultinomialDelta},
		{8, 3, 1_000, population.GenerationMethodMultinomialDelta},

		{6, 4, 5_000, population.GenerationMethodMultinomialDelta},
		{7, 4, 1_000, population.GenerationMethodMultinomialDelta},
		{8, 4, 1_000, population.GenerationMethodMultinomialDelta},

		{6, 2, 5_000, population.GenerationMethodMultinomialDeltaStochastic},
		{7, 2, 1_000, population.GenerationMethodMultinomialDeltaStochastic},
		{8, 2, 1_000, population.GenerationMethodMultinomialDeltaStochastic},

		{6, 3, 5_000, population.GenerationMethodMultinomialDeltaStochastic},
		{7, 3, 1_000, population.GenerationMethodMultinomialDeltaStochastic},
		{8, 3, 1_000, population.GenerationMethodMultinomialDeltaStochastic},

		{6, 4, 5_000, population.GenerationMethodMultinomialDeltaStochastic},
		{7, 4, 1_000, population.GenerationMethodMultinomialDeltaStochastic},
		{8, 4, 1_000, population.GenerationMethodMultinomialDeltaStochastic},

		{6, 3, 500, population.GenerationMethodMultinomialSampling},
		{7, 3, 500, population.GenerationMethodMultinomialSampling},
		{6, 4, 500, population.GenerationMethodMultinomialSampling},
		{7, 4, 500, population.GenerationMethodMultinomialSampling},
	}

	base := NewExperiment().
		WithNumRegulatoryRegions(1).
		WithMaxGenerations(5_000_000_000)

	for _, configuration := range configurations {
		method := ""
		configured := base.Clone().
			WithBindingSiteSize(configuration.BindingSiteSize).
			WithNumRegulatoryRegions(configuration.NumRegulatoryRegions).
			WithNumPopulations(configuration.NumPopulations)
		switch configuration.Method {
		case population.GenerationMethodMultinomialDelta:
			configured = configured.WithGenerationMethod(population.GenerationMethodMultinomialDelta).
				WithGenerationsToApplyDeltaCorrection(1000)
			method = "∆1000"
		case population.GenerationMethodMultinomialDeltaStochastic:
			configured = configured.WithGenerationMethod(population.GenerationMethodMultinomialDeltaStochastic)
			method = "∆S"
		case population.GenerationMethodMultinomialSampling:
			configured = configured.WithGenerationMethod(population.GenerationMethodMultinomialSampling)
			method = "MS"
		}
		for _, selectionFactor := range MultiplicativeSelectionFactors {
			configured := configured.Clone().
				WithMultiplicativeFitnessGain(selectionFactor)
			for _, gammaOConfiguration := range gammaOConfigurations {
				suite.CloneAndAdd(configured,
					"III-B - %s - W%d - m%d - %.3f - %s",
					gammaOConfiguration.Regime,
					configuration.BindingSiteSize,
					configuration.NumRegulatoryRegions,
					selectionFactor,
					method).
					WithDisallowBackMutations(gammaOConfiguration.DisallowBackMutations).
					WithRequireFixedOrder(gammaOConfiguration.RequireFixedOrder)
			}
		}
	}
}

func AddSecIIIC() {
	suite := AddExperimentSuite("sec-III-C",
		"Evolution with necessary coordination with variying m and W")

	type GammaOConfiguration struct {
		Regime                string
		DisallowBackMutations bool
		RequireFixedOrder     bool
	}

	gammaOConfigurations := []GammaOConfiguration{
		{"ɣ1 - OA", false, false},
	}

	NecessaryCoordinationFitnessGain := 2.0

	type Configuration struct {
		BindingSiteSize      int
		NumRegulatoryRegions int
		NumPopulations       int
	}

	configurations := []Configuration{
		{6, 2, 1_000},
		{7, 2, 500},
		{6, 3, 1_000},
		{7, 3, 500},
	}

	for _, method := range []population.GenerationMethod{population.GenerationMethodMultinomialDelta, population.GenerationMethodMultinomialDeltaStochastic} {
		base := NewExperiment().
			WithNumRegulatoryRegions(1).
			WithGenerationMethod(method).
			WithMaxGenerations(5_000_000_000)
		methodName := "∆S"
		if method == population.GenerationMethodMultinomialDelta {
			base = base.WithGenerationsToApplyDeltaCorrection(1_000)
			methodName = "∆1000"
		}

		for _, configuration := range configurations {
			configured := base.Clone().
				WithBindingSiteSize(configuration.BindingSiteSize).
				WithNumRegulatoryRegions(configuration.NumRegulatoryRegions).
				WithNumPopulations(configuration.NumPopulations).
				WithNecessaryCoordinationFitnessGain(NecessaryCoordinationFitnessGain)
			for _, gammaOConfiguration := range gammaOConfigurations {
				suite.CloneAndAdd(configured,
					"III-C - %s - W%d - m%d - CF2 - %s",
					gammaOConfiguration.Regime,
					configuration.BindingSiteSize,
					configuration.NumRegulatoryRegions,
					methodName,
				).
					WithDisallowBackMutations(gammaOConfiguration.DisallowBackMutations).
					WithRequireFixedOrder(gammaOConfiguration.RequireFixedOrder)
			}
		}
	}
}

func AddSecIVA() {
	suite := AddExperimentSuite("sec-IV-A",
		"Evolution with diploid populations with m=1,2 and W=6,7",
		"We explore the effects of having 10k vs 5k population size",
		"And we look at the various selection regimes (assuming no recombination)",
		"We currently only run ~100 populations for each configuration to get a sense for how many we can afford to run")

	type BindingConfiguration struct {
		BindingSiteSize      int
		NumRegulatoryRegions int
	}

	bindingAndPopulationConfigurations := []BindingConfiguration{
		{6, 1},
		{6, 2},
	}

	type SelectionConfiguration struct {
		Regime            string
		DiploidExpression population.DiploidExpression
		BaseFitnessLevel  int
		FitnessGain       int
		NumPopulations    int
	}

	selectionConfigurations := []SelectionConfiguration{
		{"1e-2", population.DiploidExpressionDominant, 1e2, 1, 200},
		{"1e-2", population.DiploidExpressionRecessive, 1e2, 1, 200},
		{"1e-2", population.DiploidExpressionMultiplicativeRecessive, 1e2, 1, 200},
		{"1e-2", population.DipliodExpressionCodominantRecessive, 1e2, 1, 200},

		{"1e0", population.DiploidExpressionDominant, 1, 1, 1000},
		{"1e0", population.DiploidExpressionRecessive, 1, 1, 1000},
		{"1e0", population.DiploidExpressionMultiplicativeRecessive, 1, 1, 1000},
		{"1e0", population.DipliodExpressionCodominantRecessive, 1, 1, 1000},

		{"Neutral", population.DiploidExpressionDominant, 1, 0, 100},
		{"Neutral", population.DiploidExpressionRecessive, 1, 0, 100},
	}

	base := NewExperiment().
		WithNumRegulatoryRegions(1).
		WithGenerationMethod(population.GenerationMethodMultinomialSampling).
		WithDiploidPopulation().
		WithDiploidRecombinationStochasticity(population.DiploidRecombinationStochasticityNone).
		WithDiploidRecombinationRate(0).
		WithMaxGenerations(100_000_000)

	haploid_base := NewExperiment().
		WithNumRegulatoryRegions(1).
		WithGenerationMethod(population.GenerationMethodMultinomialSampling).
		WithMaxGenerations(100_000_000)

	for _, bindingAndPopulationConfiguration := range bindingAndPopulationConfigurations {
		configured := base.Clone().
			WithBindingSiteSize(bindingAndPopulationConfiguration.BindingSiteSize).
			WithNumRegulatoryRegions(bindingAndPopulationConfiguration.NumRegulatoryRegions).
			WithPopulationSize(5_000)
		configured_haploid := haploid_base.Clone().
			WithBindingSiteSize(bindingAndPopulationConfiguration.BindingSiteSize).
			WithNumRegulatoryRegions(bindingAndPopulationConfiguration.NumRegulatoryRegions).
			WithPopulationSize(10_000)
		for _, selectionConfiguration := range selectionConfigurations {
			suite.CloneAndAdd(configured,
				"IV-A - %s - %s - W%d - m%d - pop%d",
				selectionConfiguration.Regime,
				selectionConfiguration.DiploidExpression,
				bindingAndPopulationConfiguration.BindingSiteSize,
				bindingAndPopulationConfiguration.NumRegulatoryRegions,
				5_000,
			).
				WithNumPopulations(selectionConfiguration.NumPopulations).
				WithDiploidExpression(selectionConfiguration.DiploidExpression).
				WithBaseFitnessLevel(selectionConfiguration.BaseFitnessLevel).
				WithFitnessGainPerRegulatoryRegion(selectionConfiguration.FitnessGain)
			if selectionConfiguration.DiploidExpression == population.DiploidExpressionDominant {
				suite.CloneAndAdd(configured_haploid,
					"IV-A - %s - haploid - W%d - m%d - pop%d",
					selectionConfiguration.Regime,
					bindingAndPopulationConfiguration.BindingSiteSize,
					bindingAndPopulationConfiguration.NumRegulatoryRegions,
					10_000,
				).
					WithNumPopulations(selectionConfiguration.NumPopulations).
					WithBaseFitnessLevel(selectionConfiguration.BaseFitnessLevel).
					WithFitnessGainPerRegulatoryRegion(selectionConfiguration.FitnessGain)
			}
		}
	}
}

func AddSecIVB() {
	suite := AddExperimentSuite("sec-IV-B",
		"Our IV-A experiments theory.with_m(m).with_W(w).with_fitness_type_mult().with_fitness_parameter(s).with_distance_classes(3).with_disallow_back_mutations(disallow_back_mutations(go)).with_require_fixed_order(require_fixed_order(go))d that 10k haploid matches 5k diploid for both dominant and multiplicative recessive",
		"It also looks like experiments with stronger selection converge quickly enough that we could try higher m and W.",
		"So, for this set, we push out to higher m and W and we switch to a multiplicative selection regime",
		"we stick with 5k for diploids and 10k for haploids")

	type BindingAndPopulationConfiguration struct {
		BindingSiteSize      int
		NumRegulatoryRegions int
		Factor               int
	}

	bindingAndPopulationConfigurations := []BindingAndPopulationConfiguration{
		{6, 1, 4},
		{6, 2, 4},
		{6, 3, 4},
		{7, 1, 2},
		{7, 2, 2},
		{7, 3, 1},
		{8, 1, 1},
		{8, 2, 1},
	}

	type SelectionConfiguration struct {
		Regime                    string
		Diploid                   bool
		GenerationMethod          population.GenerationMethod
		DiploidExpression         population.DiploidExpression
		MultiplicativeFitnessGain float64
		PopulationSize            int
		NumPopulations            int
	}

	selectionConfigurations := []SelectionConfiguration{
		{"2", false, population.GenerationMethodMultinomialSampling, "haploid", 2.0, 10_000, 500},
		{"2", true, population.GenerationMethodMultinomialSampling, population.DiploidExpressionDominant, 2.0, 5000, 500},
		{"2", true, population.GenerationMethodMultinomialSampling, population.DiploidExpressionMultiplicativeRecessive, 2.0, 5000, 500},

		{"1.1", false, population.GenerationMethodMultinomialSampling, "haploid", 1.1, 10_000, 250},
		{"1.1", true, population.GenerationMethodMultinomialSampling, population.DiploidExpressionDominant, 1.1, 5000, 250},
		{"1.1", true, population.GenerationMethodMultinomialSampling, population.DiploidExpressionMultiplicativeRecessive, 1.1, 5000, 250},
	}

	base := NewExperiment().
		WithDiploidRecombinationStochasticity(population.DiploidRecombinationStochasticityNone).
		WithDiploidRecombinationRate(0).
		WithMaxGenerations(100_000_000)

	for _, bindingAndPopulationConfiguration := range bindingAndPopulationConfigurations {
		configured := base.Clone().
			WithBindingSiteSize(bindingAndPopulationConfiguration.BindingSiteSize).
			WithNumRegulatoryRegions(bindingAndPopulationConfiguration.NumRegulatoryRegions)
		for _, selectionConfiguration := range selectionConfigurations {
			suite.CloneAndAdd(configured,
				"IV-B - %s - %s - W%d - m%d",
				selectionConfiguration.Regime,
				selectionConfiguration.DiploidExpression,
				bindingAndPopulationConfiguration.BindingSiteSize,
				bindingAndPopulationConfiguration.NumRegulatoryRegions,
			).
				WithDiploidBoolean(selectionConfiguration.Diploid).
				WithGenerationMethod(selectionConfiguration.GenerationMethod).
				WithDiploidExpression(selectionConfiguration.DiploidExpression).
				WithMultiplicativeFitnessGain(selectionConfiguration.MultiplicativeFitnessGain).
				WithPopulationSize(selectionConfiguration.PopulationSize).
				WithNumPopulations(selectionConfiguration.NumPopulations * bindingAndPopulationConfiguration.Factor)
		}
	}
}

func AddSecIVC() {
	suite := AddExperimentSuite("sec-IV-C",
		"Our IV-B experiments validated that haploid populations continue to match diploid populations even for higher m and W.",
		"We now look at how recombination affects waiting times",
	)

	type Configuration struct {
		BindingSiteSize             int
		NumRegulatoryRegions        int
		Diploid                     bool
		Regime                      string
		MultiplicativeFitnessGain   float64
		DiploidExpression           population.DiploidExpression
		RecombinationStochastiticty population.DiploidRecombinationStochasticityType
		NumPopulations              int
	}

	configurations := []Configuration{
		{BindingSiteSize: 6, NumRegulatoryRegions: 1, Diploid: false, Regime: "2", MultiplicativeFitnessGain: 2.0, NumPopulations: 2000},
		{BindingSiteSize: 6, NumRegulatoryRegions: 1, Diploid: false, Regime: "1.1", MultiplicativeFitnessGain: 1.1, NumPopulations: 2000},
		{BindingSiteSize: 6, NumRegulatoryRegions: 1, Diploid: false, Regime: "1.01", MultiplicativeFitnessGain: 1.01, NumPopulations: 1000},
		{BindingSiteSize: 6, NumRegulatoryRegions: 1, Diploid: false, Regime: "Neutral", MultiplicativeFitnessGain: 1.0, NumPopulations: 250},

		{6, 1, true, "2", 2.0, population.DiploidExpressionDominant, population.DiploidRecombinationStochasticityNone, 2000},
		{6, 1, true, "1.1", 1.1, population.DiploidExpressionDominant, population.DiploidRecombinationStochasticityNone, 2000},
		{6, 1, true, "1.01", 1.01, population.DiploidExpressionDominant, population.DiploidRecombinationStochasticityNone, 1000},
		{6, 1, true, "Neutral", 1.0, population.DiploidExpressionDominant, population.DiploidRecombinationStochasticityNone, 250},

		{6, 1, true, "2", 2.0, population.DiploidExpressionRecessive, population.DiploidRecombinationStochasticityNone, 2000},
		{6, 1, true, "1.1", 1.1, population.DiploidExpressionRecessive, population.DiploidRecombinationStochasticityNone, 2000},
		{6, 1, true, "1.01", 1.01, population.DiploidExpressionRecessive, population.DiploidRecombinationStochasticityNone, 1000},
		{6, 1, true, "Neutral", 1.0, population.DiploidExpressionRecessive, population.DiploidRecombinationStochasticityNone, 250},

		{BindingSiteSize: 6, NumRegulatoryRegions: 2, Diploid: false, Regime: "2", MultiplicativeFitnessGain: 2.0, NumPopulations: 2000},
		{BindingSiteSize: 6, NumRegulatoryRegions: 2, Diploid: false, Regime: "1.1", MultiplicativeFitnessGain: 1.1, NumPopulations: 1000},
		{BindingSiteSize: 6, NumRegulatoryRegions: 2, Diploid: false, Regime: "1.01", MultiplicativeFitnessGain: 1.01, NumPopulations: 1000},

		{6, 2, true, "2", 2.0, population.DiploidExpressionDominant, population.DiploidRecombinationStochasticityNone, 2000},
		{6, 2, true, "1.1", 1.1, population.DiploidExpressionDominant, population.DiploidRecombinationStochasticityNone, 1000},
		{6, 2, true, "1.01", 1.01, population.DiploidExpressionDominant, population.DiploidRecombinationStochasticityNone, 1000},

		{6, 2, true, "2", 2.0, population.DiploidExpressionRecessive, population.DiploidRecombinationStochasticityNone, 2000},
		{6, 2, true, "1.1", 1.1, population.DiploidExpressionRecessive, population.DiploidRecombinationStochasticityNone, 1000},
		{6, 2, true, "1.01", 1.01, population.DiploidExpressionRecessive, population.DiploidRecombinationStochasticityNone, 1000},

		{BindingSiteSize: 6, NumRegulatoryRegions: 3, Diploid: false, Regime: "2", MultiplicativeFitnessGain: 2.0, NumPopulations: 1000},
		{BindingSiteSize: 6, NumRegulatoryRegions: 3, Diploid: false, Regime: "1.1", MultiplicativeFitnessGain: 1.1, NumPopulations: 1000},

		{6, 3, true, "2", 2.0, population.DiploidExpressionDominant, population.DiploidRecombinationStochasticityNone, 1000},
		{6, 3, true, "1.1", 1.1, population.DiploidExpressionDominant, population.DiploidRecombinationStochasticityNone, 1000},

		{6, 3, true, "2", 2.0, population.DiploidExpressionRecessive, population.DiploidRecombinationStochasticityNone, 1000},
		{6, 3, true, "1.1", 1.1, population.DiploidExpressionRecessive, population.DiploidRecombinationStochasticityNone, 1000},

		{BindingSiteSize: 7, NumRegulatoryRegions: 1, Diploid: false, Regime: "2", MultiplicativeFitnessGain: 2.0, NumPopulations: 2000},
		{BindingSiteSize: 7, NumRegulatoryRegions: 1, Diploid: false, Regime: "1.1", MultiplicativeFitnessGain: 1.1, NumPopulations: 1000},
		{BindingSiteSize: 7, NumRegulatoryRegions: 1, Diploid: false, Regime: "1.01", MultiplicativeFitnessGain: 1.01, NumPopulations: 500},

		{7, 1, true, "2", 2.0, population.DiploidExpressionDominant, population.DiploidRecombinationStochasticityNone, 2000},
		{7, 1, true, "1.1", 1.1, population.DiploidExpressionDominant, population.DiploidRecombinationStochasticityNone, 1000},
		{7, 1, true, "1.01", 1.01, population.DiploidExpressionDominant, population.DiploidRecombinationStochasticityNone, 500},

		{7, 1, true, "2", 2.0, population.DiploidExpressionRecessive, population.DiploidRecombinationStochasticityNone, 2000},
		{7, 1, true, "1.1", 1.1, population.DiploidExpressionRecessive, population.DiploidRecombinationStochasticityNone, 1000},
		{7, 1, true, "1.01", 1.01, population.DiploidExpressionRecessive, population.DiploidRecombinationStochasticityNone, 500},

		{BindingSiteSize: 7, NumRegulatoryRegions: 2, Diploid: false, Regime: "2", MultiplicativeFitnessGain: 2.0, NumPopulations: 1000},
		{BindingSiteSize: 7, NumRegulatoryRegions: 2, Diploid: false, Regime: "1.1", MultiplicativeFitnessGain: 1.1, NumPopulations: 1000},

		{7, 2, true, "2", 2.0, population.DiploidExpressionDominant, population.DiploidRecombinationStochasticityNone, 1000},
		{7, 2, true, "1.1", 1.1, population.DiploidExpressionDominant, population.DiploidRecombinationStochasticityNone, 1000},

		{7, 2, true, "2", 2.0, population.DiploidExpressionRecessive, population.DiploidRecombinationStochasticityNone, 1000},
		{7, 2, true, "1.1", 1.1, population.DiploidExpressionRecessive, population.DiploidRecombinationStochasticityNone, 1000},

		{BindingSiteSize: 8, NumRegulatoryRegions: 1, Diploid: false, Regime: "2", MultiplicativeFitnessGain: 2.0, NumPopulations: 500},
		{BindingSiteSize: 8, NumRegulatoryRegions: 1, Diploid: false, Regime: "1.1", MultiplicativeFitnessGain: 1.1, NumPopulations: 500},

		{8, 1, true, "2", 2.0, population.DiploidExpressionDominant, population.DiploidRecombinationStochasticityNone, 500},
		{8, 1, true, "1.1", 1.1, population.DiploidExpressionDominant, population.DiploidRecombinationStochasticityNone, 500},

		{8, 1, true, "2", 2.0, population.DiploidExpressionRecessive, population.DiploidRecombinationStochasticityNone, 500},
		{8, 1, true, "1.1", 1.1, population.DiploidExpressionRecessive, population.DiploidRecombinationStochasticityNone, 500},
	}

	diploidBase := NewExperiment().WithGenerationMethod(population.GenerationMethodMultinomialSampling).
		WithPopulationSize(5_000).
		WithMaxGenerations(100_000_000).
		WithDiploidBoolean(true)

	haploidBase := NewExperiment().WithPopulationSize(10_000).
		WithMaxGenerations(100_000_000)

	for _, configuration := range configurations {
		var configured *Experiment
		var name string
		if configuration.Diploid {
			name = fmt.Sprintf("%s - %s - none - W%d - m%d", configuration.Regime, configuration.DiploidExpression, configuration.BindingSiteSize, configuration.NumRegulatoryRegions)
			configured = diploidBase.Clone().WithDiploidExpression(configuration.DiploidExpression).WithDiploidRecombinationStochasticity(configuration.RecombinationStochastiticty)
		} else {
			name = fmt.Sprintf("%s - haploid - W%d - m%d", configuration.Regime, configuration.BindingSiteSize, configuration.NumRegulatoryRegions)
			configured = haploidBase.Clone().WithGenerationsToApplyDeltaCorrection(1000)

		}
		suite.CloneAndAdd(configured, "IV-C - %s", name).WithBindingSiteSize(configuration.BindingSiteSize).
			WithNumRegulatoryRegions(configuration.NumRegulatoryRegions).
			WithMultiplicativeFitnessGain(configuration.MultiplicativeFitnessGain).
			WithNumPopulations(configuration.NumPopulations)
	}
}
