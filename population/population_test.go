package population_test

import (
	"encoding/json"
	"sync"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/onsi/godot/population"
)

var _ = Describe("Population", func() {
	Describe("setting up luca", func() {
		var p population.PopulationParameters
		BeforeEach(func() {
			p = population.DefaultPopulationParameters().WithNumRegulatoryRegions(3).WithBaseFitnessLevel(1).WithFitnessGainPerRegulatoryRegion(10)
		})
		Context("when the binding site is allowed in the initial sequence", func() {
			BeforeEach(func() {
				p = p.WithAllowBindingSiteInInitialSequence(true).WithBindingSiteSize(3)
			})

			Context("for haploids", func() {
				It("correctly configures the sequence entries and bitmasks", func() {
					var pop *population.Population
					var luca *population.Member
					for attempt := 0; attempt < 10; attempt++ {
						pop = population.NewPopulation(p)
						luca = pop.Members[0]
						if luca.SequenceEntries[0].BindingSiteTargetIndex > -1 && luca.SequenceEntries[1].BindingSiteTargetIndex > -1 && luca.SequenceEntries[2].BindingSiteTargetIndex > -1 {
							break
						}
						pop = nil
					}
					Ω(pop).ShouldNot(BeNil())
					Ω(luca.SequenceEntries[0].MatchingBitmask).Should(BeEquivalentTo(0b001))
					Ω(luca.SequenceEntries[1].MatchingBitmask).Should(BeEquivalentTo(0b010))
					Ω(luca.SequenceEntries[2].MatchingBitmask).Should(BeEquivalentTo(0b100))

					Ω(luca.Fitness).Should(Equal(31.0))
					Ω(luca.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b111))
					Ω(luca.Winner).Should(BeTrue())
				})
			})

			Context("for diploids", func() {
				BeforeEach(func() {
					p = p.WithDiploidPopulation()
				})
				It("correctly configures the sequence entries and bitmasks", func() {
					var pop *population.Population
					var luca *population.Member
					for attempt := 0; attempt < 10; attempt++ {
						pop = population.NewPopulation(p)
						luca = pop.Members[0]
						if luca.SequenceEntries[0].BindingSiteTargetIndex > -1 && luca.SequenceEntries[2].BindingSiteTargetIndex > -1 && luca.SequenceEntries[4].BindingSiteTargetIndex > -1 {
							break
						}
						pop = nil
					}
					Ω(pop).ShouldNot(BeNil())
					Ω(luca.SequenceEntries[0].MatchingBitmask).Should(BeEquivalentTo(0b000001))
					Ω(luca.SequenceEntries[1].MatchingBitmask).Should(BeEquivalentTo(0b000001))
					Ω(luca.SequenceEntries[2].MatchingBitmask).Should(BeEquivalentTo(0b000100))
					Ω(luca.SequenceEntries[3].MatchingBitmask).Should(BeEquivalentTo(0b000100))
					Ω(luca.SequenceEntries[4].MatchingBitmask).Should(BeEquivalentTo(0b010000))
					Ω(luca.SequenceEntries[5].MatchingBitmask).Should(BeEquivalentTo(0b010000))

					Ω(luca.Fitness).Should(Equal(31.0))
					Ω(luca.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b111111))
					Ω(luca.Winner).Should(BeTrue())
				})

			})

		})
	})

	Describe("a true end-to-end test", func() {
		It("returns meaningful results", SpecTimeout(time.Second*30), func(ctx SpecContext) {
			seed := uint64(GinkgoRandomSeed())

			var p *population.Population
			for attempt := 0; attempt < 5; attempt++ {
				AddReportEntry("Attempt", attempt, ReportEntryVisibilityFailureOrVerbose)
				AddReportEntry("Seed", seed+uint64(attempt), ReportEntryVisibilityFailureOrVerbose)
				p = population.NewPopulation(population.DefaultPopulationParameters().
					WithGenerationMethod(population.GenerationMethodMultinomialDelta).
					WithSeed(seed + uint64(attempt)).
					WithPopulationSize(1000).
					WithMutationRate(1e-8).
					WithNumRegulatoryRegions(3).
					WithWinningThreshold(500).
					WithAllowBindingSiteInInitialSequence(false).
					WithBindingSiteSize(3).
					WithRegulatoryRegionSize(20).
					WithBaseFitnessLevel(1).
					WithFitnessGainPerRegulatoryRegion(10))

				var interruptResult population.PopulationStatus
				statusC := make(chan chan<- population.PopulationStatus, 1)
				c := make(chan population.PopulationStatus)
				wg := &sync.WaitGroup{}
				wg.Add(1)
				go func() {
					p.Run(ctx, statusC, population.DefaultPopulationRuntimeConfig().WithMaxGenerations(100_000_000))
					wg.Done()
				}()
				statusC <- c
				Eventually(ctx, c).WithTimeout(time.Second).Should(Receive(&interruptResult))
				if interruptResult.Generation == 0 {
					statusC <- c
					Eventually(ctx, c).WithTimeout(time.Second).Should(Receive(&interruptResult))
				}
				Ω(interruptResult.Generation).Should(BeNumerically(">", 0))
				wg.Wait()
				if p.WinningGeneration > 0 {
					break
				}
			}
			Ω(p.WinningGeneration).Should(BeNumerically(">", 0))
			Ω(p.FirstWinnerGeneration).Should(BeNumerically(">", 0))
			Ω(p.FirstWinnerGeneration).Should(BeNumerically("<", p.WinningGeneration))
			Ω(p.Generation).Should(Equal(p.WinningGeneration))
			Ω(p.FitnessBins).Should(ContainElement(And(
				HaveField("Fitness", 31.0),
				HaveField("Count", BeNumerically(">=", 500)),
			)))
			Ω(p.NumWinners).Should(BeNumerically(">=", 500))
			Ω(p.NumCumulativeMutations).Should(BeNumerically(">", 0))
			Ω(p.NumCumulativeRecombinations).Should(BeNumerically("==", 0))
		})
	})

	Describe("persisting and resuming simulations", func() {
		It("works for haploids", SpecTimeout(time.Second*30), func(ctx SpecContext) {
			params := population.DefaultPopulationParameters().
				WithSeed(17).
				WithGenerationMethod(population.GenerationMethodMultinomialSampling).
				WithAllowBindingSiteInInitialSequence(false).
				WithNumRegulatoryRegions(3).
				WithBindingSiteSize(6).
				WithBaseFitnessLevel(10).
				WithWinningThreshold(10_000)

			config := population.DefaultPopulationRuntimeConfig().WithMaxGenerations(3_000_000)

			pSingleRun := population.NewPopulation(params)
			pSingleRun.Run(ctx, nil, config)
			Ω(pSingleRun.FirstWinnerGeneration).Should(BeNumerically(">", 0))
			Ω(pSingleRun.WinningGeneration).Should(BeNumerically(">", pSingleRun.FirstWinnerGeneration+10))
			Ω(pSingleRun.HasWinningGeneration()).Should(BeTrue())

			pPausedRun := population.NewPopulation(params)
			pPausedRun.Run(ctx, nil, config.WithMaxGenerations(pSingleRun.FirstWinnerGeneration/2))
			Ω(pPausedRun.Generation).Should(Equal(pSingleRun.FirstWinnerGeneration / 2))
			Ω(pPausedRun.WinningGeneration).Should(BeNumerically("==", -1))
			Ω(pPausedRun.FirstWinnerGeneration).Should(BeNumerically("==", -1))
			Ω(pPausedRun.HasWinningGeneration()).Should(BeFalse())

			marshaled, err := pPausedRun.Marshal()
			Ω(err).ShouldNot(HaveOccurred())

			pResumedRun, err := population.UnmarshalPopulation(marshaled)
			Ω(err).ShouldNot(HaveOccurred())
			pResumedRun.Run(ctx, nil, config.WithMaxGenerations(pSingleRun.FirstWinnerGeneration+10))
			Ω(pResumedRun.FirstWinnerGeneration).Should(Equal(pSingleRun.FirstWinnerGeneration))
			Ω(pResumedRun.Generation).Should(Equal(pSingleRun.FirstWinnerGeneration + 10))
			Ω(pResumedRun.WinningGeneration).Should(BeNumerically("==", -1))
			Ω(pPausedRun.HasWinningGeneration()).Should(BeFalse())

			marshaled, err = pResumedRun.Marshal()
			Ω(err).ShouldNot(HaveOccurred())

			pFinalRun, err := population.UnmarshalPopulation(marshaled)
			Ω(err).ShouldNot(HaveOccurred())
			pFinalRun.Run(ctx, nil, config.WithMaxGenerations(3_000_000))

			pFinalRun.Result.TimeElapsed = pSingleRun.Result.TimeElapsed
			Ω(pFinalRun.Result).Should(Equal(pSingleRun.Result))
			Ω(pFinalRun.HasWinningGeneration()).Should(BeTrue())

			//running again should have no effect
			pFinalRun.Run(ctx, nil, config.WithMaxGenerations(4_000_000))
			Ω(pFinalRun.Result).Should(Equal(pSingleRun.Result))
		})

		It("works for diploids", SpecTimeout(time.Second*30), func(ctx SpecContext) {
			params := population.DefaultPopulationParameters().
				WithSeed(17).
				WithGenerationMethod(population.GenerationMethodMultinomialSampling).
				WithDiploidPopulation().
				WithAllowBindingSiteInInitialSequence(false).
				WithNumRegulatoryRegions(2).
				WithBindingSiteSize(6).
				WithDiploidExpression(population.DiploidExpressionDominant).
				WithDiploidRecombinationStochasticity(population.DiploidRecombinationStochasticityFull).
				WithPopulationSize(5_000).
				WithBaseFitnessLevel(2).
				WithWinningThreshold(5_000)

			config := population.DefaultPopulationRuntimeConfig().WithMaxGenerations(3_000_000)

			pSingleRun := population.NewPopulation(params)
			pSingleRun.Run(ctx, nil, config)
			Ω(pSingleRun.FirstWinnerGeneration).Should(BeNumerically(">", 0))
			Ω(pSingleRun.WinningGeneration).Should(BeNumerically(">", pSingleRun.FirstWinnerGeneration+10))
			Ω(pSingleRun.HasWinningGeneration()).Should(BeTrue())

			pPausedRun := population.NewPopulation(params)
			pPausedRun.Run(ctx, nil, config.WithMaxGenerations(pSingleRun.FirstWinnerGeneration/2))
			Ω(pPausedRun.Generation).Should(Equal(pSingleRun.FirstWinnerGeneration / 2))
			Ω(pPausedRun.WinningGeneration).Should(BeNumerically("==", -1))
			Ω(pPausedRun.FirstWinnerGeneration).Should(BeNumerically("==", -1))
			Ω(pPausedRun.HasWinningGeneration()).Should(BeFalse())

			marshaled, err := pPausedRun.Marshal()
			Ω(err).ShouldNot(HaveOccurred())

			pResumedRun, err := population.UnmarshalPopulation(marshaled)
			Ω(err).ShouldNot(HaveOccurred())
			pResumedRun.Run(ctx, nil, config.WithMaxGenerations(pSingleRun.FirstWinnerGeneration+10))
			Ω(pResumedRun.FirstWinnerGeneration).Should(Equal(pSingleRun.FirstWinnerGeneration))
			Ω(pResumedRun.Generation).Should(Equal(pSingleRun.FirstWinnerGeneration + 10))
			Ω(pResumedRun.WinningGeneration).Should(BeNumerically("==", -1))
			Ω(pPausedRun.HasWinningGeneration()).Should(BeFalse())

			marshaled, err = pResumedRun.Marshal()
			Ω(err).ShouldNot(HaveOccurred())

			pFinalRun, err := population.UnmarshalPopulation(marshaled)
			Ω(err).ShouldNot(HaveOccurred())
			pFinalRun.MaxGenerations = 3_000_000
			pFinalRun.Run(ctx, nil, config.WithMaxGenerations(3_000_000))

			pFinalRun.Result.TimeElapsed = pSingleRun.Result.TimeElapsed
			Ω(pFinalRun.Result).Should(Equal(pSingleRun.Result))
			Ω(pFinalRun.HasWinningGeneration()).Should(BeTrue())

			//running again should have no effect
			pFinalRun.Run(ctx, nil, config.WithMaxGenerations(4_000_000))
			Ω(pFinalRun.Result).Should(Equal(pSingleRun.Result))
		})

		Context("when the winning generation has been found", func() {
			It("only persists the result and returns silently when run", SpecTimeout(time.Second*30), func(ctx SpecContext) {
				params := population.DefaultPopulationParameters().
					WithSeed(17).
					WithGenerationMethod(population.GenerationMethodMultinomialSampling).
					WithAllowBindingSiteInInitialSequence(false).
					WithNumRegulatoryRegions(3).
					WithBindingSiteSize(6).
					WithBaseFitnessLevel(10).
					WithWinningThreshold(10_000)

				config := population.DefaultPopulationRuntimeConfig().WithMaxGenerations(3_000_000)

				p := population.NewPopulation(params)
				p.Run(ctx, nil, config)
				Ω(p.HasWinningGeneration()).Should(BeTrue())

				marshaled, err := p.Marshal()
				Ω(err).ShouldNot(HaveOccurred())
				Ω(marshaled.Full).Should(BeNil())

				Ω(p.HasMoreToRun(config)).Should(BeFalse())

				result := map[string]any{}
				Ω(json.Unmarshal(marshaled.Header, &result)).Should(Succeed())
				//stores parameters
				Ω(result["Seed"]).Should(BeEquivalentTo(17))
				//stores results
				Ω(result["WinningGeneration"]).Should(BeEquivalentTo(p.WinningGeneration))
				//does not store anything else
				Ω(result).ShouldNot(HaveKey("MemberSeuqenceEntriesBankIndices"))
				Ω(result).ShouldNot(HaveKey("PersistedSequenceBank"))
				Ω(result).ShouldNot(HaveKey("RandState"))

				p2, err := population.UnmarshalPopulation(marshaled)
				Ω(err).ShouldNot(HaveOccurred())
				Ω(p2.HasWinningGeneration()).Should(BeTrue())
				Ω(p2.Result).Should(Equal(p.Result))
				Ω(p2.PopulationParameters).Should(Equal(p.PopulationParameters))

				//no-op
				p2.Run(ctx, nil, config)
				Ω(p2.Result).Should(Equal(p.Result))
			})
		})
	})

	Describe("HasMoreToRun", func() {
		pop := func(generation, winningGeneration int) *population.Population {
			header, err := json.Marshal(population.PersistedPopulation{
				Result: population.Result{
					Generation:        generation,
					WinningGeneration: winningGeneration,
				},
			})
			Ω(err).ShouldNot(HaveOccurred())
			pop, err := population.UnmarshalPopulation(&population.MarshaledPopulation{Header: header})
			Ω(err).ShouldNot(HaveOccurred())
			return pop
		}

		It("returns true if the winning generation is -1 and we still have generations to look through", func() {
			Ω(pop(100, -1).HasMoreToRun(population.DefaultPopulationRuntimeConfig().WithMaxGenerations(101))).Should(BeTrue())
		})

		It("returns false if winning generation is > -1", func() {
			Ω(pop(100, 20).HasMoreToRun(population.DefaultPopulationRuntimeConfig().WithMaxGenerations(101))).Should(BeFalse())
		})

		It("return false if we no longer have generations to look through", func() {
			Ω(pop(100, -1).HasMoreToRun(population.DefaultPopulationRuntimeConfig().WithMaxGenerations(100))).Should(BeFalse())
		})
	})
})
