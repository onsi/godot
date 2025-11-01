package population_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/onsi/godot/population"
)

var _ = Describe("PopulationParameters", func() {
	Describe("encoding and decoding population parameters into a hierarchical string", func() {
		It("errors if the string is empty or does not begin with /", func() {
			_, err := population.DecodePopulationParameters("")
			Ω(err).Should(HaveOccurred())

			_, err = population.DecodePopulationParameters(population.DefaultPopulationParameters().Encode()[1:])
			Ω(err).Should(HaveOccurred())
		})

		It("can be encoded and decoded via a string-key", func() {
			encoded := population.DefaultPopulationParameters().Encode()
			Ω(population.DecodePopulationParameters(encoded)).Should(Equal(population.DefaultPopulationParameters()))
		})

		It("supports haploid and diploid populations", func() {
			params := population.DefaultPopulationParameters()
			encoded := params.Encode()
			Ω(population.DecodePopulationParameters(encoded)).Should(Equal(params))
			Ω(encoded).Should(HavePrefix("/haploid"))

			params = params.WithDiploidPopulation()
			encoded = params.Encode()
			Ω(population.DecodePopulationParameters(encoded)).Should(Equal(params))
			Ω(encoded).Should(HavePrefix("/diploid"))
		})

		DescribeTable("supports roundtrip encoding and decoding for the relevant edgecases", func(p population.PopulationParameters, additionalChecks ...any) {
			Ω(population.DecodePopulationParameters(p.Encode())).Should(Equal(p))
			for _, check := range additionalChecks {
				switch c := check.(type) {
				case population.FitnessMethod:
					Ω(p.FitnessMethod).Should(Equal(c))
				case population.DiploidRecombinationStochasticityType:
					Ω(p.DiploidRecombinationStochasticity).Should(Equal(c))
				case population.DiploidExpression:
					Ω(p.DiploidExpression).Should(Equal(c))
				case population.GenerationMethod:
					Ω(p.GenerationMethod).Should(Equal(c))
				}
			}

			Ω(p.HeaderKey()).Should(Equal(p.Encode()))
			Ω(p.FullKey()).Should(Equal(p.Encode() + "/full"))
		},
			func(p population.PopulationParameters, additionalChecks ...any) string {
				return p.Encode()
			},
			Entry(nil, population.DefaultPopulationParameters().WithBaseFitnessLevel(10).WithFitnessGainPerRegulatoryRegion(5), population.FitnessMethodAdditive),
			Entry(nil, population.DefaultPopulationParameters().WithMultiplicativeFitnessGain(12.0), population.FitnessMethodMultiplicative),
			Entry(nil, population.DefaultPopulationParameters().WithNecessaryCoordinationFitnessGain(12.0), population.FitnessMethodNecessaryCoordination),

			Entry(nil, population.DefaultPopulationParameters().WithMutationRate(2.14e-3)),

			Entry(nil, population.DefaultPopulationParameters().WithDiploidPopulation().WithDiploidRecombinationStochasticity(population.DiploidRecombinationStochasticityNone).WithDiploidRecombinationRate(1e-3), population.DiploidRecombinationStochasticityNone),
			Entry(nil, population.DefaultPopulationParameters().WithDiploidPopulation().WithDiploidRecombinationStochasticity(population.DiploidRecombinationStochasticityFull).WithDiploidRecombinationRate(1e-4), population.DiploidRecombinationStochasticityFull),
			Entry(nil, population.DefaultPopulationParameters().WithDiploidPopulation().WithDiploidRecombinationStochasticity(population.DiploidRecombinationStochasticityAnchored).WithDiploidRecombinationRate(1e-5), population.DiploidRecombinationStochasticityAnchored),

			Entry(nil, population.DefaultPopulationParameters().WithDiploidPopulation().WithDiploidExpression(population.DiploidExpressionDominant), population.DiploidExpressionDominant),
			Entry(nil, population.DefaultPopulationParameters().WithDiploidPopulation().WithDiploidExpression(population.DiploidExpressionRecessive), population.DiploidExpressionRecessive),
			Entry(nil, population.DefaultPopulationParameters().WithDiploidPopulation().WithDiploidExpression(population.DiploidExpressionMultiplicativeRecessive), population.DiploidExpressionMultiplicativeRecessive),
			Entry(nil, population.DefaultPopulationParameters().WithDiploidPopulation().WithDiploidExpression(population.DipliodExpressionCodominantRecessive), population.DipliodExpressionCodominantRecessive),

			Entry(nil, population.DefaultPopulationParameters().WithGenerationMethod(population.GenerationMethodMultinomialSampling), population.GenerationMethodMultinomialSampling),
			Entry(nil, population.DefaultPopulationParameters().WithGenerationsToApplyDeltaCorrection(2).WithGenerationMethod(population.GenerationMethodMultinomialDelta), population.GenerationMethodMultinomialDelta),
			Entry(nil, population.DefaultPopulationParameters().WithAllowBindingSiteInInitialSequence(true), population.GenerationMethodMultinomialSampling),
			Entry(nil, population.DefaultPopulationParameters().WithDisallowBackMutations(true), population.GenerationMethodMultinomialSampling),
			Entry(nil, population.DefaultPopulationParameters().WithRequireFixedOrder(true), population.GenerationMethodMultinomialSampling),
		)
	})

	Describe("Diploid-specific support", func() {
		It("can tell when its haploid vs diploid", func() {
			Ω(population.DefaultPopulationParameters().IsHaploid()).Should(BeTrue())
			Ω(population.DefaultPopulationParameters().IsDiploid()).Should(BeFalse())
			Ω(population.DefaultPopulationParameters().WithDiploidPopulation().IsHaploid()).Should(BeFalse())
			Ω(population.DefaultPopulationParameters().WithDiploidPopulation().IsDiploid()).Should(BeTrue())
		})

		It("doubles the number of regulatory regions when asked fo rthe total number", func() {
			Ω(population.DefaultPopulationParameters().WithNumRegulatoryRegions(3).TotalNumRegulatoryRegionSequences()).Should(Equal(3))
			Ω(population.DefaultPopulationParameters().WithDiploidPopulation().WithNumRegulatoryRegions(3).TotalNumRegulatoryRegionSequences()).Should(Equal(6))
		})
	})
})
