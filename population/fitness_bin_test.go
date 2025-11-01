package population_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/onsi/godot/population"
)

var _ = Describe("FitnessBin", func() {
	It("can compute its weight", func() {
		fb := population.FitnessBin{Fitness: 19, Count: 27, Index: 10}
		Ω(fb.Weight()).Should(Equal(19. * 27.))
	})

	Describe("FitnessBins", func() {
		var fb population.FitnessBins

		BeforeEach(func() {
			fb = population.FitnessBins{
				{Fitness: 1, Count: 10, Index: 0, SD_LastFixedGeneration: 1, SD_StochasticDeltaT: 20, SD_CountWhenStochasticDeltaTComputed: 10},
				{Fitness: 2, Count: 20, Index: 10, SD_LastFixedGeneration: 3, SD_StochasticDeltaT: 50, SD_CountWhenStochasticDeltaTComputed: 20},
				{Fitness: 3, Count: 30, Index: 30, SD_LastFixedGeneration: 5, SD_StochasticDeltaT: 100, SD_CountWhenStochasticDeltaTComputed: 30},
				{Fitness: 5, Count: 40, Index: 60, SD_LastFixedGeneration: 7, SD_StochasticDeltaT: 200, SD_CountWhenStochasticDeltaTComputed: 40},
			}
		})

		It("can stringify in a human readable format", func() {
			Ω(fb.StatusString()).Should(ContainSubstring("1.00: {{bold}}   10{{/}} 2.00: {{bold}}   20{{/}} 3.00: {{bold}}   30{{/}} 5.00: {{bold}}   40{{/}} "))
		})

		It("can compute the number of non-empty bins", func() {
			Ω(fb.NumNonempty()).Should(Equal(4))
			fb[3].Count = 0
			Ω(fb.NumNonempty()).Should(Equal(3))
			fb[1].Count = 0
			Ω(fb.NumNonempty()).Should(Equal(2))
		})

		It("can clone the bins", func() {
			clone := fb.Clone()
			Ω(clone).Should(Equal(fb))
			clone[0].Count = 999
			Ω(clone).ShouldNot(Equal(fb))
		})

		Describe("computing the insertion index for a given fitness", func() {
			Context("when a matching fitness bin is found", func() {
				It("returns the bin", func() {
					idx, found := fb.InsertionIdxForFitness(1)
					Ω(idx).Should(Equal(0))
					Ω(found).Should(BeTrue())

					idx, found = fb.InsertionIdxForFitness(2)
					Ω(idx).Should(Equal(1))
					Ω(found).Should(BeTrue())

					idx, found = fb.InsertionIdxForFitness(3)
					Ω(idx).Should(Equal(2))
					Ω(found).Should(BeTrue())

					idx, found = fb.InsertionIdxForFitness(5)
					Ω(idx).Should(Equal(3))
					Ω(found).Should(BeTrue())
				})
			})

			Context("when the closest matching fitness bin has a higher fitness", func() {
				It("returns the bin but reports not found", func() {
					idx, found := fb.InsertionIdxForFitness(0)
					Ω(idx).Should(Equal(0))
					Ω(found).Should(BeFalse())

					idx, found = fb.InsertionIdxForFitness(4)
					Ω(idx).Should(Equal(3))
					Ω(found).Should(BeFalse())
				})
			})

			Context("when the fitness is higher than any current bins", func() {
				It("returns the length of the bins and not found", func() {
					idx, found := fb.InsertionIdxForFitness(6)
					Ω(idx).Should(Equal(4))
					Ω(found).Should(BeFalse())
				})
			})
		})

		Describe("finding the bin and fitness for a given member", func() {
			It("returns the correct bin and fitness", func() {
				expectedBin := 0
				expectedFitness := 1.0
				for i := 0; i < 100; i++ {
					if i == 10 {
						expectedBin = 1
						expectedFitness = 2
					} else if i == 30 {
						expectedBin = 2
						expectedFitness = 3
					} else if i == 60 {
						expectedBin = 3
						expectedFitness = 5
					}
					Ω(fb.IdxForMemberIdx(i)).Should(Equal(expectedBin))
					Ω(fb.FitnessForMemberIdx(i)).Should(Equal(expectedFitness))
				}
			})

			It("panics if the member is out of bounds", func() {
				Ω(func() { fb.IdxForMemberIdx(100) }).Should(PanicWith("idx out of bounds"))
				Ω(func() { fb.IdxForMemberIdx(101) }).Should(PanicWith("idx out of bounds"))
			})
		})

		Describe("normalized weights", func() {
			It("returns normalized weights (i.e. they should sum up to 1)", func() {
				w := fb.NormalizedWeights()
				sum := 0.0
				for _, weight := range w {
					sum += weight
				}
				Ω(sum).Should(BeNumerically("~", 1.0, 1e-5))
				/*
					{Fitness: 1, Count: 10, Index: 0}, 10
					{Fitness: 2, Count: 20, Index: 10}, 40
					{Fitness: 3, Count: 30, Index: 30}, 90
					{Fitness: 5, Count: 40, Index: 60}, 200
					total: 340
				*/
				Ω(w[0]).Should(BeNumerically("~", 10./340., 1e-5))
				Ω(w[1]).Should(BeNumerically("~", 40./340., 1e-5))
				Ω(w[2]).Should(BeNumerically("~", 90./340., 1e-5))
				Ω(w[3]).Should(BeNumerically("~", 200./340., 1e-5))
			})
		})

		Describe("redistributed copy with counts", func() {
			It("redistributes the indices to match the counts", func() {
				rFb := fb.RedistributedCopyWithCounts([]int{20, 30, 10, 4})
				Ω(rFb).Should(Equal(population.FitnessBins{
					{Fitness: 1, Count: 20, Index: 0, SD_LastFixedGeneration: 1, SD_StochasticDeltaT: 20, SD_CountWhenStochasticDeltaTComputed: 10},
					{Fitness: 2, Count: 30, Index: 20, SD_LastFixedGeneration: 3, SD_StochasticDeltaT: 50, SD_CountWhenStochasticDeltaTComputed: 20},
					{Fitness: 3, Count: 10, Index: 50, SD_LastFixedGeneration: 5, SD_StochasticDeltaT: 100, SD_CountWhenStochasticDeltaTComputed: 30},
					{Fitness: 5, Count: 4, Index: 60, SD_LastFixedGeneration: 7, SD_StochasticDeltaT: 200, SD_CountWhenStochasticDeltaTComputed: 40},
				}))
			})
			It("removes any bins with zero counts", func() {
				rFb := fb.RedistributedCopyWithCounts([]int{0, 17, 0, 4})
				Ω(rFb).Should(Equal(population.FitnessBins{
					{Fitness: 2, Count: 17, Index: 0, SD_LastFixedGeneration: 3, SD_StochasticDeltaT: 50, SD_CountWhenStochasticDeltaTComputed: 20},
					{Fitness: 5, Count: 4, Index: 17, SD_LastFixedGeneration: 7, SD_StochasticDeltaT: 200, SD_CountWhenStochasticDeltaTComputed: 40},
				}))
			})
		})

		Describe("FitnessBinsFromFitnessCounts", func() {
			It("correctly sorts and computes the index", func() {
				Ω(population.FitnessBinsFromFitnessCounts(population.FitnessBins{
					{Fitness: 3, Count: 30, SD_LastFixedGeneration: 5, SD_StochasticDeltaT: 100, SD_CountWhenStochasticDeltaTComputed: 30},
					{Fitness: 1, Count: 10},
					{Fitness: 5, Count: 40},
					{Fitness: 2, Count: 20},
				})).Should(Equal(population.FitnessBins{
					{Fitness: 1, Count: 10, Index: 0},
					{Fitness: 2, Count: 20, Index: 10},
					{Fitness: 3, Count: 30, Index: 30, SD_LastFixedGeneration: 5, SD_StochasticDeltaT: 100, SD_CountWhenStochasticDeltaTComputed: 30},
					{Fitness: 5, Count: 40, Index: 60},
				}))
			})

			It("handles the empty case", func() {
				Ω(population.FitnessBinsFromFitnessCounts(population.FitnessBins{})).Should(Equal(population.FitnessBins{}))
			})

			It("handles the case where there's just one bin", func() {
				Ω(population.FitnessBinsFromFitnessCounts(population.FitnessBins{
					{Fitness: 3, Count: 30, Index: 10, SD_LastFixedGeneration: 5, SD_StochasticDeltaT: 100, SD_CountWhenStochasticDeltaTComputed: 30}, // borked index
				})).Should(Equal(population.FitnessBins{
					{Fitness: 3, Count: 30, Index: 0, SD_LastFixedGeneration: 5, SD_StochasticDeltaT: 100, SD_CountWhenStochasticDeltaTComputed: 30},
				}))
			})
		})
	})
})
