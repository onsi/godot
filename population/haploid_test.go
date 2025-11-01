package population_test

import (
	"fmt"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/onsi/godot/population"
)

var _ = Describe("Haploid", func() {
	Describe("NextMultinomialSamplingForHaploid", func() {
		It("should keep track of things correctly as it progresses", func() {
			seed := uint64(GinkgoRandomSeed())

			var p *population.Population
			for attempt := 0; attempt < 5; attempt++ {
				AddReportEntry("Attempt", attempt, ReportEntryVisibilityFailureOrVerbose)
				AddReportEntry("Seed", seed+uint64(attempt), ReportEntryVisibilityFailureOrVerbose)
				p = population.NewPopulation(population.DefaultPopulationParameters().
					WithGenerationMethod(population.GenerationMethodMultinomialSampling).
					WithSeed(seed + uint64(attempt)).
					WithPopulationSize(1000).
					WithMutationRate(1e-5).
					WithNumRegulatoryRegions(3).
					WithAllowBindingSiteInInitialSequence(false).
					WithBindingSiteSize(3).
					WithRegulatoryRegionSize(20).
					WithBaseFitnessLevel(1).
					WithFitnessGainPerRegulatoryRegion(10))

				matchingBitmaskForIregion := map[int]uint64{
					0: 0b0001,
					1: 0b0010,
					2: 0b0100,
				}
				i := 0
				for i = 0; i < 2000; i++ {
					p.NextMultinomialSamplingForHaploid()
					numWinners := 0
					fitnessCounts := map[float64]int{}
					for _, member := range p.Members {
						expectedBitmask := uint64(0)
						for iRegion := 0; iRegion < 3; iRegion++ {
							idx := member.SequenceEntries[iRegion].Sequence.SubsequenceIndex(p.BindingSiteTargets[iRegion])
							if idx == -1 {
								Ω(member.SequenceEntries[iRegion].BindingSiteTargetIndex).Should(Equal(-1))
							} else {
								Ω(member.SequenceEntries[iRegion].BindingSiteTargetIndex).ShouldNot(Equal(-1))
								Ω(member.SequenceEntries[iRegion].Sequence[member.SequenceEntries[iRegion].BindingSiteTargetIndex : member.SequenceEntries[iRegion].BindingSiteTargetIndex+3]).Should(Equal(p.BindingSiteTargets[iRegion])) //note that the index need not be identical as there may be a match elsewhere
							}
							if idx > -1 {
								Ω(member.SequenceEntries[iRegion].MatchingBitmask).Should(BeEquivalentTo(matchingBitmaskForIregion[iRegion]))
								expectedBitmask |= 1 << uint(iRegion)
							} else {
								Ω(member.SequenceEntries[iRegion].MatchingBitmask).Should(BeEquivalentTo(0b0000))
							}
						}
						Ω(member.MatchingSequenceEntriesBitmask).Should(Equal(expectedBitmask))
						Ω(member.Fitness).Should(Equal(p.FitnessLookup[expectedBitmask].Fitness))
						Ω(member.Winner).Should(Equal(p.FitnessLookup[expectedBitmask].Winner))
					}
					for _, member := range p.Members {
						if member.Winner {
							numWinners++
						}
						fitnessCounts[member.Fitness]++
					}
					Ω(p.NumWinners).Should(Equal(numWinners))
					fitnessCountsAsFitnessBins := population.FitnessBins{}
					for fitness, count := range fitnessCounts {
						fitnessCountsAsFitnessBins = append(fitnessCountsAsFitnessBins, &population.FitnessBin{Fitness: fitness, Count: count})
					}
					actualFitnessBins := population.FitnessBins{}
					for _, fb := range p.FitnessBins {
						if fb.Count > 0 {
							actualFitnessBins = append(actualFitnessBins, fb)
						}
					}
					Ω(actualFitnessBins).Should(Equal(population.FitnessBinsFromFitnessCounts(fitnessCountsAsFitnessBins)))
					if p.NumWinners == len(p.Members) {
						break
					}
				}
				AddReportEntry("Mini-report", fmt.Sprintf("Attempt %d: %d winners after %d generations", attempt, p.NumWinners, i), ReportEntryVisibilityFailureOrVerbose)
				if p.NumWinners == len(p.Members) {
					break
				}
			}
			Ω(p.NumWinners).Should(Equal(len(p.Members)))
		})
	})

	Describe("NextDeltaSamplingForHaploid", func() {
		It("should keep track of things correctly as it progresses", func() {
			seed := uint64(GinkgoRandomSeed())

			var p *population.Population
			for attempt := 0; attempt < 5; attempt++ {
				AddReportEntry("Attempt", attempt, ReportEntryVisibilityFailureOrVerbose)
				AddReportEntry("Seed", seed+uint64(attempt), ReportEntryVisibilityFailureOrVerbose)
				p = population.NewPopulation(population.DefaultPopulationParameters().
					WithGenerationMethod(population.GenerationMethodMultinomialDelta).
					WithSeed(seed + uint64(attempt)).
					WithPopulationSize(1000).
					WithMutationRate(1e-5).
					WithNumRegulatoryRegions(3).
					WithAllowBindingSiteInInitialSequence(false).
					WithBindingSiteSize(3).
					WithRegulatoryRegionSize(20).
					WithBaseFitnessLevel(1).
					WithFitnessGainPerRegulatoryRegion(10))

				matchingBitmaskForIregion := map[int]uint64{
					0: 0b0001,
					1: 0b0010,
					2: 0b0100,
				}
				i := 0
				for i = 0; i < 2000; i++ {
					p.NextMultinomialDeltaForHaploid()
					numWinners := 0
					fitnessCounts := map[float64]int{}
					for _, member := range p.Members {
						expectedBitmask := uint64(0)
						for iRegion := 0; iRegion < 3; iRegion++ {
							idx := member.SequenceEntries[iRegion].Sequence.SubsequenceIndex(p.BindingSiteTargets[iRegion])
							if idx == -1 {
								Ω(member.SequenceEntries[iRegion].BindingSiteTargetIndex).Should(Equal(-1))
							} else {
								Ω(member.SequenceEntries[iRegion].BindingSiteTargetIndex).ShouldNot(Equal(-1))
								Ω(member.SequenceEntries[iRegion].Sequence[member.SequenceEntries[iRegion].BindingSiteTargetIndex : member.SequenceEntries[iRegion].BindingSiteTargetIndex+3]).Should(Equal(p.BindingSiteTargets[iRegion])) //note that the index need not be identical as there may be a match elsewhere
							}
							if idx > -1 {
								Ω(member.SequenceEntries[iRegion].MatchingBitmask).Should(BeEquivalentTo(matchingBitmaskForIregion[iRegion]))
								expectedBitmask |= 1 << uint(iRegion)
							} else {
								Ω(member.SequenceEntries[iRegion].MatchingBitmask).Should(BeEquivalentTo(0b0000))
							}
						}
						Ω(member.MatchingSequenceEntriesBitmask).Should(Equal(expectedBitmask))
						Ω(member.Fitness).Should(Equal(p.FitnessLookup[expectedBitmask].Fitness))
						Ω(member.Winner).Should(Equal(p.FitnessLookup[expectedBitmask].Winner))
					}
					for _, member := range p.Members {
						if member.Winner {
							numWinners++
						}
						fitnessCounts[member.Fitness]++
					}
					Ω(p.NumWinners).Should(Equal(numWinners))
					fitnessCountsAsFitnessBins := population.FitnessBins{}
					for fitness, count := range fitnessCounts {
						fitnessCountsAsFitnessBins = append(fitnessCountsAsFitnessBins, &population.FitnessBin{Fitness: fitness, Count: count})
					}
					actualFitnessBins := population.FitnessBins{}
					for _, fb := range p.FitnessBins {
						if fb.Count > 0 {
							actualFitnessBins = append(actualFitnessBins, fb)
						}
					}
					Ω(actualFitnessBins).Should(Equal(population.FitnessBinsFromFitnessCounts(fitnessCountsAsFitnessBins)))
					if p.NumWinners == len(p.Members) {
						break
					}
				}
				AddReportEntry("Mini-report", fmt.Sprintf("Attempt %d: %d winners after %d generations", attempt, p.NumWinners, i), ReportEntryVisibilityFailureOrVerbose)
				if p.NumWinners == len(p.Members) {
					break
				}
			}
			Ω(p.NumWinners).Should(Equal(len(p.Members)))
		})
	})

	Describe("NextMultinomialDeltaStochasticForHaploid", func() {
		It("should keep track of things correctly as it progresses", func() {
			seed := uint64(GinkgoRandomSeed())

			var p *population.Population
			for attempt := 0; attempt < 5; attempt++ {
				AddReportEntry("Attempt", attempt, ReportEntryVisibilityFailureOrVerbose)
				AddReportEntry("Seed", seed+uint64(attempt), ReportEntryVisibilityFailureOrVerbose)
				p = population.NewPopulation(population.DefaultPopulationParameters().
					WithGenerationMethod(population.GenerationMethodMultinomialDeltaStochastic).
					WithSeed(seed + uint64(attempt)).
					WithPopulationSize(1000).
					WithMutationRate(1e-5).
					WithNumRegulatoryRegions(3).
					WithAllowBindingSiteInInitialSequence(false).
					WithBindingSiteSize(3).
					WithRegulatoryRegionSize(20).
					WithBaseFitnessLevel(1).
					WithFitnessGainPerRegulatoryRegion(10))

				matchingBitmaskForIregion := map[int]uint64{
					0: 0b0001,
					1: 0b0010,
					2: 0b0100,
				}
				i := 0
				for i = 0; i < 2000; i++ {
					p.NextMultinomialDeltaStochasticForHaploid()
					numWinners := 0
					fitnessCounts := map[float64]int{}
					for _, member := range p.Members {
						expectedBitmask := uint64(0)
						for iRegion := 0; iRegion < 3; iRegion++ {
							idx := member.SequenceEntries[iRegion].Sequence.SubsequenceIndex(p.BindingSiteTargets[iRegion])
							if idx == -1 {
								Ω(member.SequenceEntries[iRegion].BindingSiteTargetIndex).Should(Equal(-1))
							} else {
								Ω(member.SequenceEntries[iRegion].BindingSiteTargetIndex).ShouldNot(Equal(-1))
								Ω(member.SequenceEntries[iRegion].Sequence[member.SequenceEntries[iRegion].BindingSiteTargetIndex : member.SequenceEntries[iRegion].BindingSiteTargetIndex+3]).Should(Equal(p.BindingSiteTargets[iRegion])) //note that the index need not be identical as there may be a match elsewhere
							}
							if idx > -1 {
								Ω(member.SequenceEntries[iRegion].MatchingBitmask).Should(BeEquivalentTo(matchingBitmaskForIregion[iRegion]))
								expectedBitmask |= 1 << uint(iRegion)
							} else {
								Ω(member.SequenceEntries[iRegion].MatchingBitmask).Should(BeEquivalentTo(0b0000))
							}
						}
						Ω(member.MatchingSequenceEntriesBitmask).Should(Equal(expectedBitmask))
						Ω(member.Fitness).Should(Equal(p.FitnessLookup[expectedBitmask].Fitness))
						Ω(member.Winner).Should(Equal(p.FitnessLookup[expectedBitmask].Winner))
					}
					for _, member := range p.Members {
						if member.Winner {
							numWinners++
						}
						fitnessCounts[member.Fitness]++
					}
					Ω(p.NumWinners).Should(Equal(numWinners))
					fitnessCountsAsFitnessBins := population.FitnessBins{}
					for fitness, count := range fitnessCounts {
						fitnessCountsAsFitnessBins = append(fitnessCountsAsFitnessBins, &population.FitnessBin{Fitness: fitness, Count: count})
					}
					expectedFitnessBins := population.FitnessBinsFromFitnessCounts(fitnessCountsAsFitnessBins)
					for i, fb := range p.FitnessBins {
						Ω(fb.Count).Should(Equal(expectedFitnessBins[i].Count))
						Ω(fb.Fitness).Should(Equal(expectedFitnessBins[i].Fitness))
						Ω(fb.Index).Should(Equal(expectedFitnessBins[i].Index))
					}
					if p.NumWinners == len(p.Members) {
						break
					}
				}
				AddReportEntry("Mini-report", fmt.Sprintf("Attempt %d: %d winners after %d generations", attempt, p.NumWinners, i), ReportEntryVisibilityFailureOrVerbose)
				if p.NumWinners == len(p.Members) {
					break
				}
			}
			Ω(p.NumWinners).Should(Equal(len(p.Members)))
		})

		It("should correctly manage the delta approximation for individual bins", func() {
			p := population.NewPopulation(population.DefaultPopulationParameters().
				WithGenerationMethod(population.GenerationMethodMultinomialDeltaStochastic).
				WithSeed(uint64(GinkgoRandomSeed())).
				WithPopulationSize(10_000).
				WithMutationRate(0). //no mutations allowed
				WithAllowBindingSiteInInitialSequence(false))

			// we're going to set up some artificial fitness bins and then make sure the Right Thing Happens

			p.Generation = 1_000_000
			p.FitnessBins = population.FitnessBins{
				// a new bin - i.e. SD_LastFixedGeneration = 0 - so it should generate a stochastic deltaT
				{Fitness: 1, Count: 1000, Index: 0, SD_LastFixedGeneration: 0, SD_StochasticDeltaT: 0, SD_CountWhenStochasticDeltaTComputed: 0},
				// a bin with a count that grew substantially - it should recompute ∆T
				{Fitness: 1.0001, Count: 2000, Index: 1000, SD_LastFixedGeneration: p.Generation - 1, SD_StochasticDeltaT: 2, SD_CountWhenStochasticDeltaTComputed: 4000},
				// a bin with a count that shrank substantially - it should recompute ∆T
				{Fitness: 1.0002, Count: 3000, Index: 3000, SD_LastFixedGeneration: p.Generation - 1, SD_StochasticDeltaT: 2, SD_CountWhenStochasticDeltaTComputed: 1000},
				// a bin which is due for the correction
				{Fitness: 1.0003, Count: 4000, Index: 6000, SD_LastFixedGeneration: p.Generation - 5, SD_StochasticDeltaT: 5, SD_CountWhenStochasticDeltaTComputed: 3900},
			}
			p.NextMultinomialDeltaStochasticForHaploid()

			// bin 0 should have had its ∆T computed
			Ω(p.FitnessBins[0].SD_LastFixedGeneration).Should(Equal(p.Generation))
			Ω(p.FitnessBins[0].SD_StochasticDeltaT).Should(BeNumerically(">", 0))
			Ω(p.FitnessBins[0].SD_CountWhenStochasticDeltaTComputed).Should(Equal(p.FitnessBins[0].Count))

			// bin 1 should have had its ∆T recomputed
			Ω(p.FitnessBins[1].SD_LastFixedGeneration).Should(Equal(p.Generation - 1))
			Ω(p.FitnessBins[1].SD_StochasticDeltaT).Should(BeNumerically(">", 2))
			Ω(p.FitnessBins[1].SD_CountWhenStochasticDeltaTComputed).Should(Equal(p.FitnessBins[1].Count))

			// bin 2 should have had its ∆T recomputed
			Ω(p.FitnessBins[2].SD_LastFixedGeneration).Should(Equal(p.Generation - 1))
			Ω(p.FitnessBins[2].SD_StochasticDeltaT).Should(BeNumerically(">", 2))
			Ω(p.FitnessBins[2].SD_CountWhenStochasticDeltaTComputed).Should(Equal(p.FitnessBins[2].Count))

			// bin 3 should have had the correction applied
			Ω(p.FitnessBins[3].SD_LastFixedGeneration).Should(Equal(p.Generation))
			Ω(p.FitnessBins[3].SD_StochasticDeltaT).Should(BeNumerically(">", 5))
			Ω(p.FitnessBins[3].SD_CountWhenStochasticDeltaTComputed).Should(Equal(p.FitnessBins[3].Count))

			pointers := map[string]int{}
			bin := p.FitnessBins[3]
			for j := bin.Index; j < bin.Index+bin.Count; j++ {
				pointers[fmt.Sprintf("%p", p.Members[j])]++
			}
			Ω(len(pointers)).Should(Equal(1))
		})
	})
})
