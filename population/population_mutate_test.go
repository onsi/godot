package population_test

import (
	"math"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/onsi/godot/population"
	"github.com/onsi/godot/rand"
)

func Min(arr ...int) int {
	min := math.MaxInt32
	for _, val := range arr {
		if val < min {
			min = val
		}
	}
	return min
}

func Max(arr ...int) int {
	max := math.MinInt32
	for _, val := range arr {
		if val > max {
			max = val
		}
	}
	return max
}

var _ = Describe("PopulationMutate", func() {
	var pop *population.Population
	var params population.PopulationParameters
	BeforeEach(func() {
		params = population.DefaultPopulationParameters()
		params.Seed = uint64(GinkgoRandomSeed() + int64(CurrentSpecReport().NumAttempts))
	})

	JustBeforeEach(func() {
		pop = population.NewPopulation(params)
	})

	It("correctly computes the global genome size", func() {
		Ω(pop.GlobalGenomeSize).Should(Equal(pop.PopulationSize * pop.NumRegulatoryRegions * pop.RegulatoryRegionSize))
	})

	Describe("MutationsThisRound", func() {
		BeforeEach(func() {
			params.MutationRate = 1e-4
		})
		It("generates a well-formed set of mutations", func() {
			mutations := pop.MutationsThisRound()
			Ω(Min(mutations...)).Should(BeNumerically(">=", 0))
			Ω(Max(mutations...)).Should(BeNumerically("<", pop.GlobalGenomeSize))
			mutationCounts := make(map[int]int)
			for _, mutation := range mutations {
				mutationCounts[mutation]++
			}
			Ω(mutationCounts).Should(HaveLen(len(mutations)))
		}, MustPassRepeatedly(100))
	})

	Describe("RecombinationsThisRound", func() {
		BeforeEach(func() {
			params = params.WithDiploidPopulation().WithDiploidRecombinationRate(1e-4).WithMutationRate(0)
		})
		It("generates a well-formed set of mutations", func() {
			mutations := pop.RecombinationsThisRound()
			Ω(Min(mutations...)).Should(BeNumerically(">=", 0))
			Ω(Max(mutations...)).Should(BeNumerically("<", pop.GlobalGenomeSize))
			mutationCounts := make(map[int]int)
			for _, mutation := range mutations {
				mutationCounts[mutation]++
			}
			Ω(mutationCounts).Should(HaveLen(len(mutations)))
		}, MustPassRepeatedly(100))
	})

	Describe("IndicesForMutationLocation", func() {
		It("computes the correct indices", func() {
			r := rand.NewFastRand(params.Seed)
			memberIdx := r.Intn(pop.PopulationSize)
			regionIdx := r.Intn(pop.NumRegulatoryRegions)
			nucleotideIdx := r.Intn(pop.RegulatoryRegionSize)
			mutationLocation := memberIdx*pop.MemberGenomeSize + regionIdx*pop.RegulatoryRegionSize + nucleotideIdx
			memberIdxOut, regionIdxOut, nucleotideIdxOut := pop.IndicesForMutationLocation(mutationLocation)
			Ω([]int{memberIdxOut, regionIdxOut, nucleotideIdxOut}).Should(Equal([]int{memberIdx, regionIdx, nucleotideIdx}))
		}, MustPassRepeatedly(100))
	})

	Describe("Mutate (without disabling backmutations)", func() {
		BeforeEach(func() {
			params.MutationRate = 1e-4
		})

		It("maintains the correct fitness bins as it mutates", func() {
			numMutations := 0
			for round := 0; round < 50; round++ {
				mutations := pop.MutationsThisRound()
				numMutations += len(mutations)
				pop.FitnessBins, pop.NumWinners = pop.Mutate(mutations, pop.Members, pop.FitnessBins, pop.NumWinners)
				numWinners := 0
				for _, fb := range pop.FitnessBins {
					for j := fb.Index; j < fb.Index+fb.Count; j++ {
						Ω(pop.Members[j].Fitness).Should(Equal(fb.Fitness))
						if pop.Members[j].Winner {
							numWinners++
						}
					}
				}
				Ω(numWinners).Should(Equal(pop.NumWinners))
			}
			Ω(numMutations).Should(Equal(pop.NumCumulativeMutations + pop.NumCumulativeDisallowedMutations))
		})
	})

	Describe("Mutate (with disabling backmutations)", func() {
		BeforeEach(func() {
			params.MutationRate = 1e-4
			params.DisallowBackMutations = true
		})

		It("maintains the correct fitness bins as it mutates", func() {
			numMutations := 0
			totalFitness := 0.0
			for round := 0; round < 50; round++ {
				mutations := pop.MutationsThisRound()
				numMutations += len(mutations)
				pop.FitnessBins, pop.NumWinners = pop.Mutate(mutations, pop.Members, pop.FitnessBins, pop.NumWinners)
				currentTotalFitness := 0.0
				numWinners := 0
				for _, fb := range pop.FitnessBins {
					for j := fb.Index; j < fb.Index+fb.Count; j++ {
						Ω(pop.Members[j].Fitness).Should(Equal(fb.Fitness))
						currentTotalFitness += fb.Fitness
						if pop.Members[j].Winner {
							numWinners++
						}
					}
				}
				Ω(currentTotalFitness).Should(BeNumerically(">=", totalFitness))
				totalFitness = currentTotalFitness
				Ω(numWinners).Should(Equal(pop.NumWinners))
			}
			Ω(numMutations).Should(Equal(pop.NumCumulativeMutations + pop.NumCumulativeDisallowedMutations))
		})
	})

	Describe("Mutate (Diploid support)", func() {
		BeforeEach(func() {
			// this high mutation rate and small binding site size should conspire to
			// ensure we have winners even when we require recessive expression
			// but this could fail every once in a (long) while
			params = params.WithDiploidPopulation().
				WithDiploidExpression(population.DiploidExpressionRecessive).
				WithMutationRate(1e-4).
				WithRegulatoryRegionSize(500).
				WithBindingSiteSize(4).
				WithNumRegulatoryRegions(1)
		})

		It("counts winners as they appear/disappear", func() {
			numMutations := 0
			for round := 0; round < 200; round++ {
				mutations := pop.MutationsThisRound()
				numMutations += len(mutations)
				pop.FitnessBins, pop.NumWinners = pop.Mutate(mutations, pop.Members, pop.FitnessBins, pop.NumWinners)
				numWinners := 0
				for _, fb := range pop.FitnessBins {
					for j := fb.Index; j < fb.Index+fb.Count; j++ {
						Ω(pop.Members[j].Fitness).Should(Equal(fb.Fitness))
						if pop.Members[j].Winner {
							numWinners++
						}
					}
				}
				Ω(numWinners).Should(Equal(pop.NumWinners))
			}
			Ω(numMutations).Should(Equal(pop.NumCumulativeMutations + pop.NumCumulativeDisallowedMutations))
			Ω(pop.NumWinners).Should(BeNumerically(">", 0))
		})
	})

})
