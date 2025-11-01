package population_test

import (
	"fmt"
	"sort"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/onsi/godot/population"
	"github.com/onsi/godot/rand"
	"github.com/onsi/godot/sequence"
	. "github.com/onsi/godot/testhelpers"
)

func idsByFitness(m population.Members) []float64 {
	out := make([]float64, len(m))
	for i, m := range m {
		out[i] = m.Fitness
	}
	return out
}
func idsByBitmask(m population.Members) []uint64 {
	out := make([]uint64, len(m))
	for i, m := range m {
		out[i] = m.MatchingSequenceEntriesBitmask
	}
	return out
}
func idByBitmask(m *population.Member) uint64 {
	return m.MatchingSequenceEntriesBitmask
}

func countWinners(m population.Members) int {
	count := 0
	for _, m := range m {
		if m.Winner {
			count++
		}
	}
	return count
}

var _ = Describe("Members", func() {
	DescribeTableSubtree("CloneAndMutate - for Haploids",
		func(p population.PopulationParameters) {
			var m *population.Member

			var sb *population.SequenceBank
			var bindingSiteTarget0, bindingSiteTarget1 sequence.Sequence
			var seqEnt0, seqEnt1, seqEntDest *population.SequenceEntry
			var fitnessLookup []*population.FitnessAndWinner

			var r = func() rand.Rand {
				magicSeed := uint64(17) // we pick a seed that ensure OneInt(r, 3) returns 0 so we can write some deterministic tests
				return rand.NewFastRand(magicSeed)
			}

			It("validates we have the right seed", func() {
				Ω(rand.OneInt(r(), 3)).Should(Equal(0)) // A=>C, C=>G, G=>T, T=>A
			})

			BeforeEach(func() {
				p = p.WithNumRegulatoryRegions(2).WithDisallowBackMutations(false).WithRequireFixedOrder(false)

				fitnessLookup = population.GenerateFitnessLookup(p)

				sb = population.NewSequenceBank(4, 20)
				seqEnt0, seqEnt1, seqEntDest = sb.Next(), sb.Next(), sb.Next()
				seqEnt0.Sequence, seqEnt1.Sequence = S("AAAAAAAAAAAAAAAAAAAA"), S("CCCCCCCCCCCCCCCCCCCC")

				m = M(seqEnt0, seqEnt1, fitnessLookup)
			})

			Context("when there isn't already a binding site target match", func() {
				Context("and the mutation doesn't find it", func() {
					var clone *population.Member
					var didMutate bool

					BeforeEach(func() {
						bindingSiteTarget0 = S("TTT")
						clone, didMutate = m.CloneAndMutate(p, fitnessLookup, seqEntDest, r(), 0, 3, bindingSiteTarget0)
					})

					It("accepts the mutation but doesn't change fitness", func() {
						Ω(didMutate).Should(BeTrue())
						Ω(clone).Should(Equal(M(seqEntDest, seqEnt1, fitnessLookup)))
						Ω(clone.Fitness).Should(Equal(m.Fitness), "just double-checking to make clear that fitness didn't change")

						Ω(seqEntDest.Sequence).Should(Equal(S("AAACAAAAAAAAAAAAAAAA")), "ensuring the mutation actually happened")
						Ω(seqEntDest.MatchingBitmask).Should(BeEquivalentTo(0))
						Ω(seqEntDest.BindingSiteTargetIndex).Should(Equal(-1))
					})

					//these tests apply across the board but are included at this nesting level

					It("doesn't mess with the original sequence", func() {
						Ω(seqEnt0.Sequence).Should(Equal(S("AAAAAAAAAAAAAAAAAAAA")))
					})

					It("doesn't mess with the original member", func() {
						Ω(m).Should(Equal(M(seqEnt0, seqEnt1, fitnessLookup)))
					})

					It("ensures that changes to the returned object don't change the original member", func() {
						clone.Fitness = 1000

						// the mutated sequence is a new sequence entry
						clone.SequenceEntries[0].Sequence = S("G")
						Ω(seqEnt0.Sequence).Should(Equal(S("AAAAAAAAAAAAAAAAAAAA")))
						Ω(m).Should(Equal(M(seqEnt0, seqEnt1, fitnessLookup)))

						// the unmutated sequence is the same previous sequence entry (so changing it without cloning it would be bad!)
						clone.SequenceEntries[1].Sequence = S("G")
						Ω(seqEnt1.Sequence).Should(Equal(S("G")))
						Ω(m).Should(Equal(M(seqEnt0, seqEnt1, fitnessLookup)))

						// the SequenceEntries slice is its own thing
						clone.SequenceEntries = append(clone.SequenceEntries, seqEnt0)
						Ω(m.SequenceEntries).Should(HaveLen(2))
					})
				})

				Context("and the mutation finds it", func() {
					BeforeEach(func() {
						bindingSiteTarget1 = S("CGC")
					})

					It("accepts the mutation and changes the fitness", func() {
						clone, didMutate := m.CloneAndMutate(p, fitnessLookup, seqEntDest, r(), 1, 3, bindingSiteTarget1)
						Ω(didMutate).Should(BeTrue())
						Ω(clone).Should(Equal(M(seqEnt0, seqEntDest, fitnessLookup)))

						Ω(clone.Winner).Should(BeFalse())
						Ω(clone.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b10))

						Ω(seqEntDest.Sequence).Should(Equal(S("CCCGCCCCCCCCCCCCCCCC")))
						Ω(seqEntDest.MatchingBitmask).Should(BeEquivalentTo(0b10))
						Ω(seqEntDest.BindingSiteTargetIndex).Should(Equal(2))

						bindingSiteTarget0 = S("CAA")
						seqEntDestB := sb.Next()
						clone, didMutate = clone.CloneAndMutate(p, fitnessLookup, seqEntDestB, r(), 0, 17, bindingSiteTarget0)
						Ω(didMutate).Should(BeTrue())
						Ω(clone).Should(Equal(M(seqEntDestB, seqEntDest, fitnessLookup)))

						Ω(clone.Winner).Should(BeTrue())
						Ω(clone.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b11))

						Ω(seqEntDestB.Sequence).Should(Equal(S("AAAAAAAAAAAAAAAAACAA")))
						Ω(seqEntDestB.MatchingBitmask).Should(BeEquivalentTo(0b01))
						Ω(seqEntDestB.BindingSiteTargetIndex).Should(Equal(17))
					})
				})
			})

			Context("when there is already a binding site target match", func() {
				BeforeEach(func() {
					bindingSiteTarget0 = S("ATA")
					bindingSiteTarget1 = S("CGC")
					m = M(UpdateSeqEnt(seqEnt0, S("ATAAAAAAAAAAAAAAAAAA"), bindingSiteTarget0, 0),
						UpdateSeqEnt(seqEnt1, S("CCGCCCCCCCCCCCCCCCCC"), bindingSiteTarget1, 1), fitnessLookup)
				})

				Context("and the mutation removes it", func() {
					It("accepts the mutation and adjusts the fitnesss and winning status", func() {
						clone, didMutate := m.CloneAndMutate(p, fitnessLookup, seqEntDest, r(), 1, 2, bindingSiteTarget1)
						Ω(didMutate).Should(BeTrue())
						Ω(clone).Should(Equal(M(seqEnt0, seqEntDest, fitnessLookup)))
						Ω(clone.Winner).Should(BeFalse())
						Ω(clone.Fitness).Should(BeNumerically("<", m.Fitness))
						Ω(clone.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b01))

						Ω(seqEntDest.Sequence).Should(Equal(S("CCTCCCCCCCCCCCCCCCCC")))
						Ω(seqEntDest.MatchingBitmask).Should(BeEquivalentTo(0b00))
						Ω(seqEntDest.BindingSiteTargetIndex).Should(Equal(-1))
					})
				})

				Context("and the mutation keeps it", func() {
					It("accepts the mutation and maintains the fitness and winning status", func() {
						clone, didMutate := m.CloneAndMutate(p, fitnessLookup, seqEntDest, r(), 0, 3, bindingSiteTarget0)
						Ω(didMutate).Should(BeTrue())
						Ω(clone).Should(Equal(M(seqEntDest, seqEnt1, fitnessLookup)))
						Ω(clone.Winner).Should(BeTrue())
						Ω(clone.Fitness).Should(Equal(m.Fitness))
						Ω(clone.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b11))

						Ω(seqEntDest.Sequence).Should(Equal(S("ATACAAAAAAAAAAAAAAAA")))
						Ω(seqEntDest.MatchingBitmask).Should(BeEquivalentTo(0b01))
						Ω(seqEntDest.BindingSiteTargetIndex).Should(Equal(0))
					})
				})
			})

			Context("when there is more than one binding site target match", func() {
				BeforeEach(func() {
					bindingSiteTarget0 = S("ATA")
					bindingSiteTarget1 = S("CGC")

					m = M(UpdateSeqEnt(seqEnt0, S("ATAAAAAAAAAAAAAAAAAA"), bindingSiteTarget0, 0),
						UpdateSeqEnt(seqEnt1, S("CCGCGCCCCCCCCCCCCCCC"), bindingSiteTarget1, 1), fitnessLookup)
				})

				Context("and the mutation removes one", func() {
					It("accepts the mutation but does not lower the fitness", func() {
						clone, didMutate := m.CloneAndMutate(p, fitnessLookup, seqEntDest, r(), 1, 1, bindingSiteTarget1)
						Ω(didMutate).Should(BeTrue())
						Ω(clone).Should(Equal(M(seqEnt0, seqEntDest, fitnessLookup)))
						Ω(clone.Winner).Should(BeTrue())
						Ω(clone.Fitness).Should(Equal(m.Fitness))
						Ω(clone.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b11))

						Ω(seqEntDest.Sequence).Should(Equal(S("CGGCGCCCCCCCCCCCCCCC")))
						Ω(seqEntDest.MatchingBitmask).Should(BeEquivalentTo(0b10))
						Ω(seqEntDest.BindingSiteTargetIndex).Should(Equal(3))
					})
				})
			})

			Context("when fixed order is required", func() {
				BeforeEach(func() {
					p = p.WithRequireFixedOrder(true)
					fitnessLookup = population.GenerateFitnessLookup(p)
					m = M(seqEnt0, seqEnt1, fitnessLookup)
				})

				It("only adds to fitness if the binding sites appear sequentially", func() {
					//first we do sequence #2
					bindingSiteTarget1 = S("CGC")
					clone, didMutate := m.CloneAndMutate(p, fitnessLookup, seqEntDest, r(), 1, 3, bindingSiteTarget1)
					Ω(didMutate).Should(BeTrue())
					Ω(clone).Should(Equal(M(seqEnt0, seqEntDest, fitnessLookup)))
					Ω(clone.Winner).Should(BeFalse())
					Ω(clone.Fitness).Should(Equal(m.Fitness)) //still at the zero-level
					Ω(clone.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b10))

					//now we do sequence #1
					bindingSiteTarget0 = S("ACA")
					seqEntDestB := sb.Next()
					clone, didMutate = clone.CloneAndMutate(p, fitnessLookup, seqEntDestB, r(), 0, 1, bindingSiteTarget0)
					Ω(didMutate).Should(BeTrue())
					Ω(clone).Should(Equal(M(seqEntDestB, seqEntDest, fitnessLookup)))
					Ω(clone.Winner).Should(BeTrue())
					Ω(clone.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b11))
				})
			})

			Context("when back-mutations are disallowed", func() {
				BeforeEach(func() {
					p = p.WithDisallowBackMutations(true)
				})

				Context("and arbitrary order is allowed", func() {
					BeforeEach(func() {
						fitnessLookup = population.GenerateFitnessLookup(p)
						bindingSiteTarget0 = S("ACA")
						bindingSiteTarget1 = S("CGC")

						m = M(UpdateSeqEnt(seqEnt0, S("AAAAAAAAAAAAAAAAAAAA"), bindingSiteTarget0, 0),
							UpdateSeqEnt(seqEnt1, S("CCCCCCCCCCCCCCCCCCCC"), bindingSiteTarget1, 1), fitnessLookup)
					})
					It("allows forward mutations but disallows back mutations", func() {
						clone, didMutate := m.CloneAndMutate(p, fitnessLookup, seqEntDest, r(), 1, 2, bindingSiteTarget1)
						Ω(didMutate).Should(BeTrue())
						Ω(clone).Should(Equal(M(seqEnt0, seqEntDest, fitnessLookup)))
						Ω(clone.Winner).Should(BeFalse())
						Ω(clone.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b10))
						Ω(seqEntDest.Sequence).Should(Equal(S("CCGCCCCCCCCCCCCCCCCC")))

						seqEntDestB := sb.Next()
						dup := clone.Clone()
						clone, didMutate = clone.CloneAndMutate(p, fitnessLookup, seqEntDestB, r(), 1, 3, bindingSiteTarget1)
						Ω(didMutate).Should(BeFalse())
						Ω(dup).Should(Equal(clone))
					})

					It("allows back mutations that might lose the site in one region but wouldn't lose it elsewhere", func() {
						m = M(UpdateSeqEnt(seqEnt0, S("AAAAAAAAAAAAAAAAAAAA"), bindingSiteTarget0, 0),
							UpdateSeqEnt(seqEnt1, S("CCGCGCCCCCCCCCCCCCCC"), bindingSiteTarget1, 1), fitnessLookup)

						clone, didMutate := m.CloneAndMutate(p, fitnessLookup, seqEntDest, r(), 1, 2, bindingSiteTarget1)
						Ω(didMutate).Should(BeTrue())
						Ω(clone).Should(Equal(M(seqEnt0, seqEntDest, fitnessLookup)))
						Ω(clone.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b10))
						Ω(seqEntDest.Sequence).Should(Equal(S("CCTCGCCCCCCCCCCCCCCC")))

						seqEntDestB := sb.Next()
						dup := clone.Clone()
						clone, didMutate = clone.CloneAndMutate(p, fitnessLookup, seqEntDestB, r(), 1, 4, bindingSiteTarget1)
						Ω(didMutate).Should(BeFalse())
						Ω(dup).Should(Equal(clone))
					})
				})

				Context("and fixed order is required", func() {
					BeforeEach(func() {
						p = p.WithRequireFixedOrder(true)
						fitnessLookup = population.GenerateFitnessLookup(p)
					})

					It("disallows back mutations for non-silent regions", func() {
						bindingSiteTarget0 = S("ACA")
						bindingSiteTarget1 = S("CGC")

						m = M(UpdateSeqEnt(seqEnt0, S("AAAACAAAAAAAAAAAAAAA"), bindingSiteTarget0, 0), //has it here...
							UpdateSeqEnt(seqEnt1, S("CGCCCCCCCCCCCCCCCCCC"), bindingSiteTarget1, 1), fitnessLookup) //...so this region is not silent

						clone, didMutate := m.CloneAndMutate(p, fitnessLookup, seqEntDest, r(), 1, 2, bindingSiteTarget1)
						Ω(didMutate).Should(BeFalse())
						Ω(clone).Should(Equal(m))
						Ω(clone.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b11))
					})

					It("allows back mutations for silent regions", func() {
						bindingSiteTarget0 = S("ACA")
						bindingSiteTarget1 = S("CGC")

						m = M(UpdateSeqEnt(seqEnt0, S("AAAAAAAAAAAAAAAAAAAA"), bindingSiteTarget0, 0), //does not have it here...
							UpdateSeqEnt(seqEnt1, S("CGCCCCCCCCCCCCCCCCCC"), bindingSiteTarget1, 1), fitnessLookup) //...so this region is not silent

						clone, didMutate := m.CloneAndMutate(p, fitnessLookup, seqEntDest, r(), 1, 2, bindingSiteTarget1)
						Ω(didMutate).Should(BeTrue())
						Ω(clone).Should(Equal(M(seqEnt0, seqEntDest, fitnessLookup)))
						Ω(clone.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b00))
					})
				})
			})
		},
		Entry("Additive", population.DefaultPopulationParameters().
			WithBaseFitnessLevel(10).
			WithFitnessGainPerRegulatoryRegion(1)),
		Entry("Multiplicative", population.DefaultPopulationParameters().
			WithMultiplicativeFitnessGain(2.0)),
		Entry("Necessary-Condition", population.DefaultPopulationParameters().
			WithNecessaryCoordinationFitnessGain(10.0)),
	)

	Describe("CloneAndMutate - for Diploids", func() {
		var r = func() rand.Rand {
			magicSeed := uint64(17) // we pick a seed that ensure OneInt(r, 3) returns 0 so we can write some deterministic tests
			return rand.NewFastRand(magicSeed)
		}

		It("assigns the correct bitmasks and computes the correct fitnesses", func() {
			p := population.DefaultPopulationParameters().WithDiploidPopulation().WithNumRegulatoryRegions(3).WithDiploidExpression(population.DiploidExpressionDominant)
			fitnessLookup := population.GenerateFitnessLookup(p)

			sb := population.NewSequenceBank(12, 20)
			seqEnt0Odd, seqEnt0Even := sb.Next(), sb.Next()
			seqEnt1Odd, seqEnt1Even := sb.Next(), sb.Next()
			seqEnt2Odd, seqEnt2Even := sb.Next(), sb.Next()

			seqEntDest0Odd, seqEntDest0Even := sb.Next(), sb.Next()
			seqEntDest1Odd, seqEntDest1Even := sb.Next(), sb.Next()
			seqEntDest2Odd, seqEntDest2Even := sb.Next(), sb.Next()

			bindingSiteTarget0 := S("ACA")
			bindingSiteTarget1 := S("CGC")
			bindingSiteTarget2 := S("GTG")

			seqEnt0Odd = UpdateSeqEnt(seqEnt0Odd, S("AAAAAAAAAAAAAAAAAAAA"), bindingSiteTarget0, 0, IsDiploid)
			seqEnt0Even = UpdateSeqEnt(seqEnt0Even, S("AAAAAAAAACAAAAAAAAAA"), bindingSiteTarget0, 1, IsDiploid)

			seqEnt1Odd = UpdateSeqEnt(seqEnt1Odd, S("CCCCCCCCCCCCCCCCCCCC"), bindingSiteTarget1, 2, IsDiploid)
			seqEnt1Even = UpdateSeqEnt(seqEnt1Even, S("CCCCCCCCCCCCCCCCCCCC"), bindingSiteTarget1, 3, IsDiploid)

			seqEnt2Odd = UpdateSeqEnt(seqEnt2Odd, S("GGGGGGGGGGGGGGGTGGGG"), bindingSiteTarget2, 4, IsDiploid)
			seqEnt2Even = UpdateSeqEnt(seqEnt2Even, S("GGGGGGGGGGGGGGGGGGGG"), bindingSiteTarget2, 5, IsDiploid)

			Ω(seqEnt0Odd.BindingSiteTargetIndex).Should(Equal(-1))
			Ω(seqEnt0Odd.MatchingBitmask).Should(BeEquivalentTo(0b000000))
			Ω(seqEnt0Even.BindingSiteTargetIndex).Should(Equal(8))
			Ω(seqEnt0Even.MatchingBitmask).Should(BeEquivalentTo(0b000001))

			Ω(seqEnt1Odd.BindingSiteTargetIndex).Should(Equal(-1))
			Ω(seqEnt1Odd.MatchingBitmask).Should(BeEquivalentTo(0b000000))
			Ω(seqEnt1Even.BindingSiteTargetIndex).Should(Equal(-1))
			Ω(seqEnt1Even.MatchingBitmask).Should(BeEquivalentTo(0b000000))

			Ω(seqEnt2Odd.BindingSiteTargetIndex).Should(Equal(14))
			Ω(seqEnt2Odd.MatchingBitmask).Should(BeEquivalentTo(0b010000))
			Ω(seqEnt2Even.BindingSiteTargetIndex).Should(Equal(-1))
			Ω(seqEnt2Even.MatchingBitmask).Should(BeEquivalentTo(0b000000))

			m := M(seqEnt0Odd, seqEnt0Even, seqEnt1Odd, seqEnt1Even, seqEnt2Odd, seqEnt2Even, fitnessLookup, IsDiploid)
			Ω(m.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b010010))
			Ω(m.Winner).Should(BeFalse())

			//find 0-odd
			clone, didMutate := m.CloneAndMutate(p, fitnessLookup, seqEntDest0Odd, r(), 0, 3, bindingSiteTarget0)
			Ω(didMutate).Should(BeTrue())
			Ω(seqEntDest0Odd.Sequence).Should(Equal(S("AAACAAAAAAAAAAAAAAAA")))
			Ω(seqEntDest0Odd.MatchingBitmask).Should(BeEquivalentTo(0b000001))
			Ω(seqEntDest0Odd.BindingSiteTargetIndex).Should(Equal(2))
			Ω(clone.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b010011))
			Ω(clone.Winner).Should(BeFalse())

			//lose 0-even
			clone, didMutate = clone.CloneAndMutate(p, fitnessLookup, seqEntDest0Even, r(), 1, 8, bindingSiteTarget0)
			Ω(didMutate).Should(BeTrue())
			Ω(seqEntDest0Even.Sequence).Should(Equal(S("AAAAAAAACCAAAAAAAAAA")))
			Ω(seqEntDest0Even.MatchingBitmask).Should(BeEquivalentTo(0b000000))
			Ω(seqEntDest0Even.BindingSiteTargetIndex).Should(Equal(-1))
			Ω(clone.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b010001))
			Ω(clone.Winner).Should(BeFalse())

			//find 1-odd
			clone, didMutate = clone.CloneAndMutate(p, fitnessLookup, seqEntDest1Odd, r(), 2, 3, bindingSiteTarget1)
			Ω(didMutate).Should(BeTrue())
			Ω(seqEntDest1Odd.Sequence).Should(Equal(S("CCCGCCCCCCCCCCCCCCCC")))
			Ω(seqEntDest1Odd.MatchingBitmask).Should(BeEquivalentTo(0b000100))
			Ω(seqEntDest1Odd.BindingSiteTargetIndex).Should(Equal(2))
			Ω(clone.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b010101))
			Ω(clone.Winner).Should(BeTrue())

			//find 1-even
			clone, didMutate = clone.CloneAndMutate(p, fitnessLookup, seqEntDest1Even, r(), 3, 5, bindingSiteTarget1)
			Ω(didMutate).Should(BeTrue())
			Ω(seqEntDest1Even.Sequence).Should(Equal(S("CCCCCGCCCCCCCCCCCCCC")))
			Ω(seqEntDest1Even.MatchingBitmask).Should(BeEquivalentTo(0b000100))
			Ω(seqEntDest1Even.BindingSiteTargetIndex).Should(Equal(4))
			Ω(clone.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b011101))
			Ω(clone.Winner).Should(BeTrue())

			//lose 2-odd
			clone, didMutate = clone.CloneAndMutate(p, fitnessLookup, seqEntDest2Odd, r(), 4, 14, bindingSiteTarget2)
			Ω(didMutate).Should(BeTrue())
			Ω(seqEntDest2Odd.Sequence).Should(Equal(S("GGGGGGGGGGGGGGTTGGGG")))
			Ω(seqEntDest2Odd.MatchingBitmask).Should(BeEquivalentTo(0b000000))
			Ω(seqEntDest2Odd.BindingSiteTargetIndex).Should(Equal(-1))
			Ω(clone.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b001101))
			Ω(clone.Winner).Should(BeFalse())

			//find 2-even
			clone, didMutate = clone.CloneAndMutate(p, fitnessLookup, seqEntDest2Even, r(), 5, 3, bindingSiteTarget2)
			Ω(didMutate).Should(BeTrue())
			Ω(seqEntDest2Even.Sequence).Should(Equal(S("GGGTGGGGGGGGGGGGGGGG")))
			Ω(seqEntDest2Even.MatchingBitmask).Should(BeEquivalentTo(0b010000))
			Ω(seqEntDest2Even.BindingSiteTargetIndex).Should(Equal(2))
			Ω(clone.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b101101))
			Ω(clone.Winner).Should(BeTrue())

			Ω(clone).Should(Equal(M(seqEntDest0Odd, seqEntDest0Even, seqEntDest1Odd, seqEntDest1Even, seqEntDest2Odd, seqEntDest2Even, fitnessLookup, IsDiploid)))
		})
	})

	Describe("RegulatoryRegions", func() {
		It("returns the sequences in the member's regulatory regions", func() {
			m := M(SeqEnt(S("AAAA"), 0, 0, 0), SeqEnt(S("CCCC"), 0, 0, 0), SeqEnt(S("GGGG"), 0, 0, 0), SeqEnt(S("TTTT"), 0, 0, 0))
			Ω(m.RegulatoryRegions()).Should(Equal([]sequence.Sequence{S("AAAA"), S("CCCC"), S("GGGG"), S("TTTT")}))
		})
	})

	Describe("Shuffle", Label("fuzz"), MustPassRepeatedly(1000), func() {
		It("shuffles the members", func() {
			pop := population.Members{}
			seed := uint64(GinkgoRandomSeed() + int64(CurrentSpecReport().NumAttempts))
			r := rand.NewFastRand(seed)
			nPop := r.Intn(20) + 10
			for i := 0; i < nPop; i++ {
				pop = append(pop, M(uint64(i)))
			}
			originalIds := idsByBitmask(pop)
			pop.Shuffle(r)
			Ω(idsByBitmask(pop)).ShouldNot(Equal(originalIds))
			Ω(idsByBitmask(pop)).Should(ConsistOf(originalIds))
		})
	})

	Describe("AttainTargetCountsViaSampling", Label("fuzz"), MustPassRepeatedly(1000), func() {
		var parents, children population.Members
		var fb population.FitnessBins
		var r rand.Rand
		var targetCounts []int

		BeforeEach(func() {
			fb = population.FitnessBins{}
			parents = population.Members{}
			attempt := 0
			for len(parents) <= len(fb) { // tests are flaky unless we have enough parents to get _some_ amount of random distribution
				fb = population.FitnessBins{}
				parents = population.Members{}
				seed := uint64(GinkgoRandomSeed() + int64(CurrentSpecReport().NumAttempts+attempt))
				attempt += 1
				r = rand.NewFastRand(seed)
				nBins := r.Intn(7) + 3
				idx := 0
				for i := 0.0; i < float64(nBins); i++ {
					count := r.Intn(20) + 1
					fb = append(fb, &population.FitnessBin{
						Fitness: i,
						Count:   count,
						Index:   idx,
					})
					for j := 0; j < count; j++ {
						//we use MatchingSequenceEntriesBitmask as an identifier
						//compute winner randomly
						parents = append(parents, M(uint64(idx+j), float64(i), r.Intn(2) == 0))
					}
					idx += count
				}
				children = make(population.Members, len(parents))
			}
		})

		Context("with no change in target counts", func() {
			BeforeEach(func() {
				targetCounts = make([]int, len(fb))
				for i, bin := range fb {
					targetCounts[i] = bin.Count
				}
			})

			sharedTest := func(askToCountWinners bool) func() {
				return func() {
					numInitialWinners := 0
					if askToCountWinners {
						numInitialWinners = countWinners(parents)
					}
					newFb, numWinners := children.AttainTargetCountsViaSampling(r, parents, fb, targetCounts, numInitialWinners)
					Ω(newFb).Should(Equal(fb))
					Ω(children).Should(HaveLen(len(parents)))

					//first ensure the children are in the right order and correctly sampled
					for _, bin := range newFb {
						for j := bin.Index; j < bin.Index+bin.Count; j++ {
							Ω(children[j].Fitness).Should(Equal(bin.Fitness))
							Ω(idByBitmask(children[j])).Should(BeNumerically(">=", uint64(bin.Index)))
							Ω(idByBitmask(children[j])).Should(BeNumerically("<", uint64(bin.Index+bin.Count)))
						}
					}

					//and now ensure some degree of randomization
					Ω(idsByBitmask(parents)).ShouldNot(Equal(idsByBitmask(children)))
					if askToCountWinners {
						Ω(numWinners).Should(Equal(countWinners(children)))
					} else {
						Ω(numWinners).Should(Equal(0))
					}
				}
			}

			It("generates a new set of fitness bins that match the desired target counts, and fills the new members array by sampling the parent members", sharedTest(true))

			It("only counts winners if numInitialWinners (which is explicitly passed in, not computed) > 0", sharedTest(false))

		})

		Context("with a change in target counts", func() {
			BeforeEach(func() {
				fbIdx := r.Perm(len(fb))
				targetCounts = make([]int, len(fb))
				excess := 0
				total := 0
				for i := 0; i < len(fbIdx); i++ {
					excess += fb[fbIdx[i]].Count
					if i < 2 {
						//zero out the first two
						targetCounts[fbIdx[i]] = 0
					} else if i < len(fbIdx)-1 {
						targetCounts[fbIdx[i]] = r.Intn(excess)
						excess -= targetCounts[fbIdx[i]]
					} else {
						targetCounts[fbIdx[i]] = excess
					}
					total += targetCounts[fbIdx[i]]
				}
				Ω(total).Should(Equal(len(parents)))
			})

			sharedTest := func(askToCountWinners bool) func() {
				return func() {
					numInitialWinners := 0
					if askToCountWinners {
						numInitialWinners = countWinners(parents)
					}
					newFb, numWinners := children.AttainTargetCountsViaSampling(r, parents, fb, targetCounts, numInitialWinners)
					idx := 0
					expectedCounts := []int{}
					for _, tc := range targetCounts {
						if tc > 0 {
							expectedCounts = append(expectedCounts, tc)
						}
					}
					for i, bin := range newFb {
						Ω(bin.Count).Should(Equal(expectedCounts[i]))
						Ω(bin.Index).Should(Equal(idx))
						idx += bin.Count
					}
					Ω(children).Should(HaveLen(len(parents)))

					//first ensure the children are in the right order and correctly sampled
					for _, bin := range newFb {
						for j := bin.Index; j < bin.Index+bin.Count; j++ {
							Ω(children[j].Fitness).Should(Equal(bin.Fitness))
						}
					}

					//and now ensure some degree of randomization
					Ω(idsByBitmask(parents)).ShouldNot(Equal(idsByBitmask(children)))

					if askToCountWinners {
						Ω(numWinners).Should(Equal(countWinners(children)))
					} else {
						Ω(numWinners).Should(Equal(0))
					}
				}
			}

			It("generates a new set of fitness bins that match the desired target counts, and fills the new members array by sampling the parent members", sharedTest(true))

			It("only counts winners if numInitialWinners (which is explicitly passed in, not computed) > 0", sharedTest(false))
		})
	})

	Describe("AttainTargetCountsViaDeltaShuffling", Label("fuzz"), MustPassRepeatedly(1000), func() {
		var members population.Members
		var parentIds []uint64
		var fb population.FitnessBins
		var r rand.Rand
		var targetCounts []int

		BeforeEach(func() {
			fb = population.FitnessBins{}
			members = population.Members{}
			attempt := 0
			for len(members) <= len(fb) { // tests are flaky unless we have enough parents to get _some_ amount of random distribution
				fb = population.FitnessBins{}
				members = population.Members{}
				seed := uint64(GinkgoRandomSeed() + int64(CurrentSpecReport().NumAttempts+attempt))
				attempt += 1
				r = rand.NewFastRand(seed)
				nBins := r.Intn(7) + 3
				idx := 0
				for i := 0.0; i < float64(nBins); i++ {
					count := r.Intn(20) + 1
					fb = append(fb, &population.FitnessBin{
						Fitness: i,
						Count:   count,
						Index:   idx,
					})
					for j := 0; j < count; j++ {
						//we use bitmask as an identifier
						members = append(members, M(uint64(idx+j), float64(i), r.Intn(2) == 0))
					}
					idx += count
				}
				parentIds = idsByBitmask(members)
			}
		})

		Context("with no change in target counts", func() {
			BeforeEach(func() {
				targetCounts = make([]int, len(fb))
				for i, bin := range fb {
					targetCounts[i] = bin.Count
				}
			})
			It("doesn't actually do anything since there's no discernible ∆", func() {
				newFb, numWinners := members.AttainTargetCountsViaDeltaShuffling(r, fb, targetCounts, countWinners(members))
				Ω(newFb).Should(Equal(fb))

				//first ensure the members are in the right order and correctly sampled
				for _, bin := range newFb {
					for j := bin.Index; j < bin.Index+bin.Count; j++ {
						Ω(members[j].Fitness).Should(Equal(bin.Fitness))
						Ω(idByBitmask(members[j])).Should(BeNumerically(">=", uint64(bin.Index)))
						Ω(idByBitmask(members[j])).Should(BeNumerically("<", uint64(bin.Index+bin.Count)))
					}
				}

				//and now ensure some degree of randomization
				childIds := idsByBitmask(members)
				Ω(parentIds).Should(Equal(childIds))

				Ω(numWinners).Should(Equal(countWinners(members)))
			})
		})

		Context("with a change in target counts", func() {
			BeforeEach(func() {
				fbIdx := r.Perm(len(fb))
				targetCounts = make([]int, len(fb))
				excess := 0
				total := 0
				for i := 0; i < len(fbIdx); i++ {
					excess += fb[fbIdx[i]].Count
					if i < 2 {
						//zero out the first two
						targetCounts[fbIdx[i]] = 0
					} else if i < len(fbIdx)-1 {
						targetCounts[fbIdx[i]] = r.Intn(excess)
						excess -= targetCounts[fbIdx[i]]
					} else {
						targetCounts[fbIdx[i]] = excess
					}
					total += targetCounts[fbIdx[i]]
				}
				Ω(total).Should(Equal(len(members)))
			})

			It("generates a new set of fitness bins that match the desired target counts, and fills the new members array by shuffling the children at the edges", func() {
				newFb, numWinners := members.AttainTargetCountsViaDeltaShuffling(r, fb, targetCounts, countWinners(members))
				idx := 0
				expectedCounts := []int{}
				for _, tc := range targetCounts {
					if tc > 0 {
						expectedCounts = append(expectedCounts, tc)
					}
				}
				for i, bin := range newFb {
					Ω(bin.Count).Should(Equal(expectedCounts[i]))
					Ω(bin.Index).Should(Equal(idx))
					idx += bin.Count
				}
				Ω(members).Should(HaveLen(len(members)))

				//first ensure the children are in the right order and correctly sampled
				for _, bin := range newFb {
					for j := bin.Index; j < bin.Index+bin.Count; j++ {
						Ω(members[j].Fitness).Should(Equal(bin.Fitness))
					}
				}

				//and now ensure some degree of randomization
				childIds := idsByBitmask(members)
				Ω(parentIds).ShouldNot(Equal(childIds))

				Ω(numWinners).Should(Equal(countWinners(members)))
			})
		})
	})

	Describe("ApplyHighlanderDeltaCorrection", Label("fuzz"), MustPassRepeatedly(1000), func() {
		var members population.Members
		var fb population.FitnessBins
		var r rand.Rand
		BeforeEach(func() {
			seed := uint64(GinkgoRandomSeed() + int64(CurrentSpecReport().NumAttempts))
			r = rand.NewFastRand(seed)
			nBins := r.Intn(10) + 1
			fb = population.FitnessBins{}
			members = population.Members{}
			idx := 0
			for i := 0.0; i < float64(nBins); i++ {
				count := r.Intn(20) + 1
				fb = append(fb, &population.FitnessBin{
					Fitness: i,
					Count:   count,
					Index:   idx,
				})
				for j := 0; j < count; j++ {
					//we use Bitmask as an identifier
					members = append(members, M(uint64(idx+j), float64(i), r.Intn(2) == 0))
				}
				idx += count

			}
		})

		It("picks one winning member from each fitness bin and sets all members in that bin to that one winner - and reuses the winner object throughout the bin", func() {
			numWinners := members.ApplyHighlanderDeltaCorrection(r, fb)
			for i, bin := range fb {
				entities := map[uint64]int{}
				key := uint64(0)
				pointers := map[string]int{}
				for j := bin.Index; j < bin.Index+bin.Count; j++ {
					Ω(members[j].Fitness).Should(Equal(float64(i)))
					entities[idByBitmask(members[j])]++
					key = idByBitmask(members[j])
					pointers[fmt.Sprintf("%p", members[j])]++
				}
				Ω(entities).Should(HaveLen(1))
				Ω(entities[key]).Should(Equal(bin.Count))
				Ω(pointers).Should(HaveLen(1))
				Ω(key).Should(BeNumerically(">=", int32(bin.Index)))
				Ω(key).Should(BeNumerically("<", int32(bin.Index+bin.Count)))
			}
			Ω(numWinners).Should(Equal(countWinners(members)))
		})
	})

	Describe("ApplyHighlanderDeltaCorrectionToFitnessBin", Label("fuzz"), MustPassRepeatedly(1000), func() {
		var members population.Members
		var fb population.FitnessBins
		var r rand.Rand
		BeforeEach(func() {
			seed := uint64(GinkgoRandomSeed() + int64(CurrentSpecReport().NumAttempts))
			r = rand.NewFastRand(seed)
			nBins := r.Intn(10) + 1
			fb = population.FitnessBins{}
			members = population.Members{}
			idx := 0
			for i := 0.0; i < float64(nBins); i++ {
				count := r.Intn(20) + 1
				fb = append(fb, &population.FitnessBin{
					Fitness: i,
					Count:   count,
					Index:   idx,
				})
				for j := 0; j < count; j++ {
					//we use Bitmask as an identifier
					members = append(members, M(uint64(idx+j), float64(i), r.Intn(2) == 0))
				}
				idx += count

			}
		})

		It("picks one winning member from each fitness bin and sets all members in that bin to that one winner - and reuses the winner object throughout the bin", func() {
			fitnessBin := fb[r.Intn(len(fb))]
			numWinners := members.ApplyHighlanderDeltaCorrectionToFitnessBin(r, fitnessBin, countWinners(members))

			//replicate a winner from within the bin
			entities := map[uint64]int{}
			key := uint64(0)
			pointers := map[string]int{}
			for j := fitnessBin.Index; j < fitnessBin.Index+fitnessBin.Count; j++ {
				Ω(members[j].Fitness).Should(Equal(fitnessBin.Fitness))
				entities[idByBitmask(members[j])]++
				key = idByBitmask(members[j])
				pointers[fmt.Sprintf("%p", members[j])]++
			}
			Ω(entities).Should(HaveLen(1))
			Ω(entities[key]).Should(Equal(fitnessBin.Count))
			Ω(pointers).Should(HaveLen(1))
			Ω(key).Should(BeNumerically(">=", int32(fitnessBin.Index)))
			Ω(key).Should(BeNumerically("<", int32(fitnessBin.Index+fitnessBin.Count)))

			//ensure nothing else in the population was affected
			for i, bin := range fb {
				if bin == fitnessBin {
					continue
				}
				entities := map[uint64]int{}
				pointers := map[string]int{}
				for j := bin.Index; j < bin.Index+bin.Count; j++ {
					Ω(members[j].Fitness).Should(Equal(float64(i)))
					entities[idByBitmask(members[j])]++
					pointers[fmt.Sprintf("%p", members[j])]++
				}
				Ω(entities).Should(HaveLen(bin.Count))
				Ω(pointers).Should(HaveLen(bin.Count))
			}
			Ω(numWinners).Should(Equal(countWinners(members)))
		})
	})

	Describe("ApplyHighlanderDiploidDeltaCorrection", Label("fuzz"), MustPassRepeatedly(1000), func() {
		var members population.Members
		var fb population.FitnessBins
		var r rand.Rand
		BeforeEach(func() {
			seed := uint64(GinkgoRandomSeed() + int64(CurrentSpecReport().NumAttempts))
			r = rand.NewFastRand(seed)
			nBins := r.Intn(10) + 1
			fb = population.FitnessBins{}
			members = population.Members{}
			idx := 0
			for i := 0.0; i < float64(nBins); i++ {
				count := r.Intn(20) + 1
				fb = append(fb, &population.FitnessBin{
					Fitness: i,
					Count:   count,
					Index:   idx,
				})
				for j := 0; j < count; j++ {
					//we use Bitmask as an identifier
					members = append(members, M(uint64(idx+j), float64(i), r.Intn(2) == 0, IsDiploid)) //IsDiploid doesn't actually matter here, but we include it for completeness
				}
				idx += count

			}
		})

		It("picks one winning member from each fitness bin and sets all members in that bin to that one winner - and reuses the winner object throughout the bin", func() {
			numWinners := members.ApplyHighlanderDiploidDeltaCorrection(r, fb)
			for i, bin := range fb {
				entities := map[uint64]int{}
				winners := map[bool]int{}
				key := uint64(0)
				pointers := map[string]int{}
				for j := bin.Index; j < bin.Index+bin.Count; j++ {
					Ω(members[j].Fitness).Should(Equal(float64(i)))
					entities[idByBitmask(members[j])]++
					key = idByBitmask(members[j])
					pointers[fmt.Sprintf("%p", members[j])]++
					winners[members[j].Winner]++
				}
				Ω(entities).Should(HaveLen(1))
				Ω(entities[key]).Should(Equal(bin.Count))
				Ω(winners).Should(HaveLen(1))
				Ω(pointers).Should(HaveLen(bin.Count))
				Ω(key).Should(BeNumerically(">=", int32(bin.Index)))
				Ω(key).Should(BeNumerically("<", int32(bin.Index+bin.Count)))
			}
			Ω(numWinners).Should(Equal(countWinners(members)))
		})
	})

	Describe("Shuffling Operations for Delta", Label("fuzz"), func() {
		var seed uint64
		var r rand.Rand
		var m population.Members
		var nMembers int

		BeforeEach(func() {
			seed = uint64(GinkgoRandomSeed() + int64(CurrentSpecReport().NumAttempts))
			r = rand.NewFastRand(seed)
			nMembers = 200
			m = population.Members{}
			for i := 0.0; i < float64(nMembers); i++ {
				m = append(m, M(i, r.Intn(10) > 5)) //i will be assigned as the fitness which we use as an ID
			}
		})

		Describe("ClearLeftSlots", func() {
			It("clears the nClear left-most slots in the segment i:i+w", func() {
				i := r.Intn(nMembers)
				w := r.Intn(nMembers - i + 1)
				nClear := r.Intn(w + 1)
				nKeep := w - nClear
				starting := idsByFitness(m)
				numInitialWinners := countWinners(m[i : i+w])
				deltaNumWinners := m.ClearLeftSlots(r, i, w, nClear)
				final := idsByFitness(m)
				numFinalWinners := countWinners(m[i+nClear : i+w])

				By("it does not mess with anything outside the i => i+w segment")
				Ω(final[:i]).Should(Equal(starting[:i]))
				Ω(final[i+w:]).Should(Equal(starting[i+w:]))

				By("it doesn't duplicate/lose track of any elements")
				startingSegment := starting[i : i+w]
				finalSegment := final[i : i+w]
				Ω(startingSegment).Should(ConsistOf(finalSegment))

				By("it does randomly select some elements to clear and moves them to the left")
				if nClear > 6 && nKeep > 6 {
					// we should have actually randomly picked some to clear and moved them to the left
					// but we do this only if nClear > 6 and nKeep > 6 because otherwise the test is likely to fail spuriously
					// as it stands this _could_ fail but that's gonna be rare
					AddReportEntry(fmt.Sprintf("Attempt %d", CurrentSpecReport().NumAttempts), fmt.Sprintf("i: %d, w: %d, nClear: %d, seed: %d", i, w, nClear, seed), ReportEntryVisibilityFailureOrVerbose)
					Ω(startingSegment[:nClear]).ShouldNot(Equal(finalSegment[:nClear]))
				}

				Ω(numFinalWinners).Should(Equal(numInitialWinners - deltaNumWinners))
			}, MustPassRepeatedly(1000))
		})

		Describe("ClearRightSlots", func() {
			It("clears the nClear right-most slots in the segment i:i+w", func() {
				i := r.Intn(nMembers)
				w := r.Intn(nMembers - i + 1)
				nClear := r.Intn(w + 1)
				nKeep := w - nClear
				starting := idsByFitness(m)
				numInitialWinners := countWinners(m[i : i+w])
				deltaNumWinners := m.ClearRightSlots(r, i, w, nClear)
				final := idsByFitness(m)
				numFinalWinners := countWinners(m[i : i+w-nClear])

				By("it does not mess with anything outside the i => i+w segment")
				Ω(final[:i]).Should(Equal(starting[:i]))
				Ω(final[i+w:]).Should(Equal(starting[i+w:]))

				By("it doesn't duplicate/lose track of any elements")
				startingSegment := starting[i : i+w]
				finalSegment := final[i : i+w]
				Ω(startingSegment).Should(ConsistOf(finalSegment))

				By("it does randomly select some elements to clear and moves them to the left")
				if nClear > 6 && nKeep > 6 {
					// we should have actually randomly picked some to clear and moved them to the left
					// but we do this only if nClear > 6 and nKeep > 6 because otherwise the test is likely to fail spuriously
					// as it stands this _could_ fail but that's gonna be rare
					AddReportEntry(fmt.Sprintf("Attempt %d", CurrentSpecReport().NumAttempts), fmt.Sprintf("i: %d, w: %d, nClear: %d, seed: %d", i, w, nClear, seed), ReportEntryVisibilityFailureOrVerbose)
					Ω(startingSegment[w-nClear:]).ShouldNot(Equal(finalSegment[w-nClear:]))
				}

				Ω(numFinalWinners).Should(Equal(numInitialWinners - deltaNumWinners))
			}, MustPassRepeatedly(1000))

		})

		Describe("MoveRight", func() {
			It("moves i:i+w elements delta slots to the right", func() {
				i := r.Intn(nMembers)
				w := r.Intn(nMembers - i + 1)
				if nMembers == i+w {
					return
				}
				delta := r.Intn(nMembers - i - w)

				starting := idsByFitness(m)
				m.MoveRight(r, i, w, delta)
				final := idsByFitness(m)
				By("it does not mess with anything to the left of i")
				Ω(final[:i]).Should(Equal(starting[:i]))
				By("it does not mess with anything to the right of i+w+delta")
				Ω(final[i+w+delta:]).Should(Equal(starting[i+w+delta:]))

				startingSegment := starting[i : i+w]
				finalSegment := final[i+delta : i+w+delta]
				By("it moves the first delta elements of the segment to the end (without niling anything out)")
				Ω(finalSegment).Should(ConsistOf(startingSegment))
			}, MustPassRepeatedly(1000))
		})

		Describe("MoveLeft", func() {
			It("moves i:i+w elements delta slots to the left", func() {
				i := r.Intn(nMembers)
				w := r.Intn(nMembers - i + 1)
				delta := r.Intn(i + 1)

				starting := idsByFitness(m)
				m.MoveLeft(r, i, w, delta)
				final := idsByFitness(m)
				By("it does not mess with anything to the right of i+w")
				Ω(final[i+w:]).Should(Equal(starting[i+w:]))
				By("it does not mess with anything to the left of i-delta")
				Ω(final[:i-delta]).Should(Equal(starting[:i-delta]))

				startingSegment := starting[i : i+w]
				finalSegment := final[i-delta : i+w-delta]
				By("it moves the first delta elements of the segment to the end (without niling anything out)")
				Ω(finalSegment).Should(ConsistOf(startingSegment))
			}, MustPassRepeatedly(1000))
		})

		Describe("GenerateNewMembersInSlots", func() {
			It("randoml selects destw members from the sourcei:sourcei+sourcew segment and places them in desti:desti+destw", func() {
				sourcei := r.Intn(nMembers)
				desti := r.Intn(nMembers)
				if sourcei == desti {
					return
				}
				var sourcew, destw int
				if sourcei > desti {
					sourcew = r.Intn(nMembers - sourcei + 1)
					destw = r.Intn(sourcei - desti + 1)
				} else {
					destw = r.Intn(nMembers - desti + 1)
					sourcew = r.Intn(desti - sourcei + 1)
				}
				if sourcew == 0 {
					return
				}

				starting := idsByFitness(m)
				numWinnersGained := m.GenerateNewMembersInSlots(r, sourcei, sourcew, desti, destw)
				final := idsByFitness(m)
				numWinnersActuallyGained := countWinners(m[desti : desti+destw])

				By("it does not mess with anything outside the desti:desti+destw segments")
				startingUnmessedWith := []float64{}
				finalUnmessedWith := []float64{}
				for i := 0; i < nMembers; i++ {
					if desti <= i && i < desti+destw {
						continue
					}
					startingUnmessedWith = append(startingUnmessedWith, starting[i])
					finalUnmessedWith = append(finalUnmessedWith, final[i])
				}
				Ω(finalUnmessedWith).Should(Equal(startingUnmessedWith))

				By("it gets rid of all the original destination elements")
				for _, startingElem := range starting[desti : desti+destw] {
					Ω(final[desti : desti+destw]).ShouldNot(ContainElement(startingElem))
				}
				By("and replace them with elements from the source elments")
				for _, finalElem := range final[desti : desti+destw] {
					Ω(finalElem).Should(BeElementOf(starting[sourcei : sourcei+sourcew]))
				}
				Ω(numWinnersActuallyGained).Should(Equal(numWinnersGained))
			}, MustPassRepeatedly(1000))
		})
	})

	Describe("Tidying up mutants", func() {
		// in these tests we use the MatchingSequenceEntriesBitmask as an identifier
		var m population.Members
		var fb population.FitnessBins

		id := func(m *population.Member) uint64 {
			return m.MatchingSequenceEntriesBitmask
		}

		generate := func(fb population.FitnessBins) population.Members {
			out := population.Members{}
			memberIdx := 0
			for _, bin := range fb {
				for i := 0; i < bin.Count; i++ {
					out = append(out, M(uint64(memberIdx), bin.Fitness))
					memberIdx++
				}
			}
			return out
		}

		FB := func(countAndFitnesses ...int) population.FitnessBins {
			out := population.FitnessBins{}
			idx := 0
			for i := 0; i < len(countAndFitnesses); i += 2 {
				fitness := countAndFitnesses[i]
				count := countAndFitnesses[i+1]
				out = append(out, &population.FitnessBin{
					Fitness: float64(fitness),
					Count:   count,
					Index:   idx,
				})
				idx += count
			}
			return out
		}

		validateFB := func(m population.Members, fb population.FitnessBins) {
			GinkgoHelper()
			memberIdx := 0
			for _, bin := range fb {
				for i := 0; i < bin.Count; i++ {
					Ω(m[memberIdx].Fitness).Should(Equal(bin.Fitness))
					memberIdx++
				}
			}
		}

		Describe("RemoveMemberAndShiftLeft", func() {
			It("handles the case where there is just one fitness bin", func() {
				fb = FB(1, 10)
				m = generate(fb)
				i := CurrentSpecReport().NumAttempts - 1
				member, newFb := m.RemoveMemberAndShiftLeft(i, fb)
				//it pops out the right member
				Ω(id(member)).Should(Equal(uint64(i)))
				//it shifts the rest of the members left
				expectedIds := []uint64{}
				for j := 0; j < 10; j++ {
					if j != i {
						expectedIds = append(expectedIds, uint64(j))
					}
				}
				Ω(idsByBitmask(m[:9])).Should(ConsistOf(expectedIds))
				//it shifts the fitness bins left
				Ω(newFb).Should(Equal(FB(1, 9)))
				validateFB(m, newFb)
			}, MustPassRepeatedly(10))

			It("handles the case where there are many bins", func() {
				fb = FB(1, 10, 2, 5, 3, 8)
				m = generate(fb)
				i := 10
				member, newFb := m.RemoveMemberAndShiftLeft(i, fb)
				//it pops out the right member
				Ω(id(member)).Should(Equal(uint64(i)))
				//it shifts the rest of the members left
				expectedIds := []uint64{}
				for j := 0; j < 23; j++ {
					if j != i {
						expectedIds = append(expectedIds, uint64(j))
					}
				}
				Ω(idsByBitmask(m[:22])).Should(ConsistOf(expectedIds))
				//it shifts the fitness bins left
				Ω(newFb).Should(Equal(FB(1, 10, 2, 4, 3, 8)))
				validateFB(m, newFb)
			})

			It("handles the case where we remove from the right-most bin", func() {
				fb = FB(1, 10, 2, 5, 3, 8)
				m = generate(fb)
				i := 22
				member, newFb := m.RemoveMemberAndShiftLeft(i, fb)
				//it pops out the right member
				Ω(id(member)).Should(Equal(uint64(i)))
				//it shifts the rest of the members left
				expectedIds := []uint64{}
				for j := 0; j < 23; j++ {
					if j != i {
						expectedIds = append(expectedIds, uint64(j))
					}
				}
				Ω(idsByBitmask(m[:22])).Should(ConsistOf(expectedIds))
				//it shifts the fitness bins left
				Ω(newFb).Should(Equal(FB(1, 10, 2, 5, 3, 7)))
				validateFB(m, newFb)
			})

			It("handles the case where we are emptying a bin out", func() {
				fb = FB(1, 10, 2, 1, 3, 8)
				m = generate(fb)
				i := 10
				member, newFb := m.RemoveMemberAndShiftLeft(i, fb)
				//it pops out the right member
				Ω(id(member)).Should(Equal(uint64(i)))
				//it shifts the rest of the members left
				expectedIds := []uint64{}
				for j := 0; j < 19; j++ {
					if j != i {
						expectedIds = append(expectedIds, uint64(j))
					}
				}
				Ω(idsByBitmask(m[:18])).Should(ConsistOf(expectedIds))
				//it shifts the fitness bins left
				Ω(newFb).Should(Equal(FB(1, 10, 3, 8)))
				validateFB(m, newFb)
			})

			It("handles the case where we remove from the right-most bin and it empties out", func() {
				fb = FB(1, 10, 2, 5, 3, 1)
				m = generate(fb)
				i := 15
				member, newFb := m.RemoveMemberAndShiftLeft(i, fb)
				//it pops out the right member
				Ω(id(member)).Should(Equal(uint64(i)))
				//it shifts the rest of the members left
				expectedIds := []uint64{}
				for j := 0; j < 16; j++ {
					if j != i {
						expectedIds = append(expectedIds, uint64(j))
					}
				}
				Ω(idsByBitmask(m[:15])).Should(ConsistOf(expectedIds))
				//it shifts the fitness bins left
				Ω(newFb).Should(Equal(FB(1, 10, 2, 5)))
				validateFB(m, newFb)
			})
		})

		Describe("InsertMemberAndShiftRight", func() {
			const MUTANT_ID = uint64(1138)
			It("handles the case where there is one fitness bin", func() {
				fb = FB(1, 9)
				m = generate(fb)
				origIds := idsByBitmask(m)
				m = append(m, nil) // add the hole at the end

				member := M(MUTANT_ID, 1.0)
				newFb := m.InsertMemberAndShiftRight(member, fb)

				//it inserts the member
				expectedIds := append(origIds, MUTANT_ID)
				Ω(idsByBitmask(m)).Should(ConsistOf(expectedIds))

				//it updates the bins
				Ω(newFb).Should(Equal(FB(1, 10)))

				validateFB(m, newFb)
			})

			It("handles the case where there are multiple bins and we are inserting in the middle", func() {
				fb = FB(1, 10, 2, 5, 3, 8)
				m = generate(fb)
				origIds := idsByBitmask(m)
				m = append(m, nil) // add the hole at the end

				member := M(MUTANT_ID, 2.0)
				newFb := m.InsertMemberAndShiftRight(member, fb)

				//it inserts the member
				expectedIds := append(origIds, MUTANT_ID)
				Ω(idsByBitmask(m)).Should(ConsistOf(expectedIds))

				//it updates the bins
				Ω(newFb).Should(Equal(FB(1, 10, 2, 6, 3, 8)))
				validateFB(m, newFb)
			})

			It("handles the case where there are multiple bins and we are inserting in the right-most bin", func() {
				fb = FB(1, 10, 2, 5, 3, 8)
				m = generate(fb)
				origIds := idsByBitmask(m)
				m = append(m, nil) // add the hole at the end

				member := M(MUTANT_ID, 3.0)
				newFb := m.InsertMemberAndShiftRight(member, fb)

				//it inserts the member
				expectedIds := append(origIds, MUTANT_ID)
				Ω(idsByBitmask(m)).Should(ConsistOf(expectedIds))

				//it updates the bins
				Ω(newFb).Should(Equal(FB(1, 10, 2, 5, 3, 9)))
				validateFB(m, newFb)
			})

			It("handles the case where there are multiple bins and we are inserting in the left-most bin", func() {
				fb = FB(1, 10, 2, 5, 3, 8)
				m = generate(fb)
				origIds := idsByBitmask(m)
				m = append(m, nil) // add the hole at the end

				member := M(MUTANT_ID, 1.0)
				newFb := m.InsertMemberAndShiftRight(member, fb)

				//it inserts the member
				expectedIds := append(origIds, MUTANT_ID)
				Ω(idsByBitmask(m)).Should(ConsistOf(expectedIds))

				//it updates the bins
				Ω(newFb).Should(Equal(FB(1, 11, 2, 5, 3, 8)))
				validateFB(m, newFb)
			})

			It("handles the case where a new bin must be added up front", func() {
				fb = FB(2, 10, 3, 5, 4, 8)
				m = generate(fb)
				origIds := idsByBitmask(m)
				m = append(m, nil) // add the hole at the end

				member := M(MUTANT_ID, 1.0)
				newFb := m.InsertMemberAndShiftRight(member, fb)

				//it inserts the member
				expectedIds := append(origIds, MUTANT_ID)
				Ω(idsByBitmask(m)).Should(ConsistOf(expectedIds))

				//it updates the bins
				Ω(newFb).Should(Equal(FB(1, 1, 2, 10, 3, 5, 4, 8)))
				validateFB(m, newFb)
			})

			It("handles the case where a new bin must be added in the middle", func() {
				fb = FB(2, 10, 4, 5, 5, 8)
				m = generate(fb)
				origIds := idsByBitmask(m)
				m = append(m, nil) // add the hole at the end

				member := M(MUTANT_ID, 3.0)
				newFb := m.InsertMemberAndShiftRight(member, fb)

				//it inserts the member
				expectedIds := append(origIds, MUTANT_ID)
				Ω(idsByBitmask(m)).Should(ConsistOf(expectedIds))

				//it updates the bins
				Ω(newFb).Should(Equal(FB(2, 10, 3, 1, 4, 5, 5, 8)))
				validateFB(m, newFb)
			})

			It("handles the case where a new bin must be added at the end", func() {
				fb = FB(1, 10, 2, 5, 3, 8)
				m = generate(fb)
				origIds := idsByBitmask(m)
				m = append(m, nil) // add the hole at the end

				member := M(MUTANT_ID, 4.0)
				newFb := m.InsertMemberAndShiftRight(member, fb)

				//it inserts the member
				expectedIds := append(origIds, MUTANT_ID)
				Ω(idsByBitmask(m)).Should(ConsistOf(expectedIds))

				//it updates the bins
				Ω(newFb).Should(Equal(FB(1, 10, 2, 5, 3, 8, 4, 1)))
				validateFB(m, newFb)
			})
		})

		Describe("TidyUpMutants", func() {
			var r rand.Rand
			BeforeEach(func() {
				r = rand.NewFastRand(uint64(GinkgoRandomSeed() + int64(CurrentSpecReport().NumAttempts)))
			})

			It("correctly updates members", func() {
				nBins := r.Intn(10) + 1
				fbTemplate := []int{}
				for i := 0; i < nBins; i++ {
					fbTemplate = append(fbTemplate, i, r.Intn(10)+1)
				}
				fb = FB(fbTemplate...)
				m = generate(fb)
				if len(m) <= 1 {
					return
				}
				origIds := idsByBitmask(m)

				// now we're going to mutate a bunch of members
				numMutants := r.Intn(len(m) / 2)
				mutantIdxs := r.Perm(len(m))[:numMutants]
				sort.Ints(mutantIdxs)
				for _, mutantIdx := range mutantIdxs {
					m[mutantIdx].Fitness = float64(r.Intn(nBins+1) + 1) // basically fitness can be between 1 and nBins inclusive so we'll have some members that don't move into a new bin and some members that do
				}

				// now we tidy up the mutants and validate everything is in the right bin
				newFb := m.TidyUpMutants(mutantIdxs, fb)
				validateFB(m, newFb)

				//now, we also make sure we haven't lost anyone!
				Ω(idsByBitmask(m)).Should(ConsistOf(origIds))
			}, MustPassRepeatedly(1000))
		})
	})
})
