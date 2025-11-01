package population_test

import (
	"fmt"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/onsi/godot/population"
	"github.com/onsi/godot/rand"
	"github.com/onsi/godot/sequence"
	. "github.com/onsi/godot/testhelpers"
)

var _ = Describe("Diploid", func() {
	Describe("RecombineDiploid", func() {
		var p population.PopulationParameters
		var m *population.Member
		var bindingSiteTarget0, bindingSiteTarget1 sequence.Sequence
		var r rand.Rand
		var seq0A, seq0B, seq1A, seq1B *population.SequenceEntry
		var seqParentA, seqParentB *population.SequenceEntry
		var recombinedSeqEnt, additionalSeqEnt *population.SequenceEntry
		var fitnessLookup []*population.FitnessAndWinner

		BeforeEach(func() {
			p = population.DefaultPopulationParameters().WithDiploidPopulation().WithNumRegulatoryRegions(2).WithRegulatoryRegionSize(20).WithDiploidExpression(population.DiploidExpressionRecessive).WithBaseFitnessLevel(10).WithFitnessGainPerRegulatoryRegion(1)
			seed := uint64(GinkgoRandomSeed() + int64(CurrentSpecReport().NumAttempts))
			r = rand.NewFastRand(seed)
			fitnessLookup = population.GenerateFitnessLookup(p)

			bindingSiteTarget0 = S("AAC")
			bindingSiteTarget1 = S("GTT")
			sb := population.NewSequenceBank(8, 20)
			seq0A, seq0B, seq1A, seq1B, seqParentA, seqParentB, recombinedSeqEnt, additionalSeqEnt = sb.Next(), sb.Next(), sb.Next(), sb.Next(), sb.Next(), sb.Next(), sb.Next(), sb.Next()
			seq0A.Sequence = S("AAAAAAAAAAAAAAAAAAAA")
			seq0B.Sequence = S("CCCCCCCCCCCCCCCCCCCC")
			seq1A.Sequence = S("GGGGGGGGGGGGGGGGGGGG")
			seq1B.Sequence = S("TTTTTTTTTTTTTTTTTTTT")
		})

		JustBeforeEach(func() {
			//this way I just need to update the sequence and can trust the correct details are set
			UpdateSeqEnt(seq0A, seq0A.Sequence, bindingSiteTarget0, 0, IsDiploid)
			UpdateSeqEnt(seq0B, seq0B.Sequence, bindingSiteTarget0, 1, IsDiploid)
			UpdateSeqEnt(seq1A, seq1A.Sequence, bindingSiteTarget1, 2, IsDiploid)
			UpdateSeqEnt(seq1B, seq1B.Sequence, bindingSiteTarget1, 3, IsDiploid)
			//we assume we are always dealing with regulatory region 1
			UpdateSeqEnt(seqParentA, seqParentA.Sequence, bindingSiteTarget1, 2, IsDiploid)
			UpdateSeqEnt(seqParentB, seqParentB.Sequence, bindingSiteTarget1, 3, IsDiploid)
			m = M(seq0A, seq0B, seq1A, seq1B, fitnessLookup, IsDiploid)
		})

		When("DiploidRecombinationStochasticityNone", func() {
			BeforeEach(func() {
				p = p.WithDiploidRecombinationStochasticity(population.DiploidRecombinationStochasticityNone)
			})
			Context("If all the sequences are the same", func() {
				It("never claims to have recombined", func() {
					//I'm going to cheat here - because technically seqParentA and seqParentB and seq1A would have identical sequences - but that makes it hard to actually assert that no recombination occured
					// so I cheat: I know the code is comparing bank indices so I artificially make these the same but then give seqParentA and seqParentB different sequences
					seqParentA.BankIndex = seq1A.BankIndex
					seqParentA.Sequence = S("CCCCCCCCCCCCCCCCCCCC")
					seqParentB.BankIndex = seq1A.BankIndex
					seqParentB.Sequence = S("AAAAAAAAAAAAAAAAAAAA")
					didRecombine := m.RecombineDiploid(p, fitnessLookup, recombinedSeqEnt, r, 2, 5, bindingSiteTarget1, seqParentA, seqParentB)
					Ω(didRecombine).Should(BeFalse())
					Ω(m.SequenceEntries[2]).ShouldNot(Equal(recombinedSeqEnt))
					Ω(m.SequenceEntries[2].Sequence).Should(Equal(S("GGGGGGGGGGGGGGGGGGGG"))) //no change
				})
			})

			Context("if parentSeqA is different", func() {
				It("uses parentSeqA and recombines deterministically", func() {
					seqParentA.Sequence = S("CCCCCCCCCCCCCCCCCCCC")
					seqParentB.BankIndex = seq1A.BankIndex
					seqParentB.Sequence = S("AAAAAAAAAAAAAAAAAAAA")
					didRecombine := m.RecombineDiploid(p, fitnessLookup, recombinedSeqEnt, r, 2, 5, bindingSiteTarget1, seqParentA, seqParentB)
					Ω(didRecombine).Should(BeTrue())
					Ω(m.SequenceEntries[2]).Should(Equal(recombinedSeqEnt))
					Ω(m.SequenceEntries[2].Sequence).Should(Equal(S("GGGGGCCCCCCCCCCCCCCC"))) //no change
					Ω(m.SequenceEntries[2].BindingSiteTargetIndex).Should(Equal(-1))
				})
			})

			Context("if parentSeqB is different", func() {
				It("uses parentSeqB and recombines deterministically", func() {
					seqParentA.BankIndex = seq1A.BankIndex
					seqParentA.Sequence = S("CCCCCCCCCCCCCCCCCCCC")
					seqParentB.Sequence = S("AAAAAAAAAAAAAAAAAAAA")
					didRecombine := m.RecombineDiploid(p, fitnessLookup, recombinedSeqEnt, r, 2, 5, bindingSiteTarget1, seqParentA, seqParentB)
					Ω(didRecombine).Should(BeTrue())
					Ω(m.SequenceEntries[2]).Should(Equal(recombinedSeqEnt))
					Ω(m.SequenceEntries[2].Sequence).Should(Equal(S("GGGGGAAAAAAAAAAAAAAA"))) //no change
					Ω(m.SequenceEntries[2].BindingSiteTargetIndex).Should(Equal(-1))
				})
			})
		})

		Describe("computing the binding site target index, etc.", func() {
			Context("when the binding site target was previously present in seq1", func() {
				BeforeEach(func() {
					seq0A.Sequence = S("AACAAAAAAAAAAAAAAAAA")
					seq0B.Sequence = S("AACAAAAAAAAAAAAAAAAA")
					seq1A.Sequence = S("GGGGGGGGTTTTTTTTTTTT")
					seq1B.Sequence = S("TTTTTTTTTTTTTTTTGGGG")
					seqParentA.Sequence = S("AAAAAAAAAAAAAAAAATTT")
					seqParentB.Sequence = S("CCCCCCCCCCCCCCCCCCCC")
				})

				Context("and we haven't messed with it", func() {
					It("preserves it (actually, this is a bit more comprehensive a test than that)", func() {
						Ω(m.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b0111))
						Ω(m.SequenceEntries[2].BindingSiteTargetIndex).Should(Equal(7))
						didRecombine := m.RecombineDiploid(p, fitnessLookup, recombinedSeqEnt, r, 2, 10, bindingSiteTarget1, seqParentA, seqParentB)
						Ω(didRecombine).Should(BeTrue())
						Ω(recombinedSeqEnt).Should(Equal(m.SequenceEntries[2]))
						Ω(m.SequenceEntries[2].Sequence).Should(Equal(S("GGGGGGGGTTAAAAAAATTT")))
						Ω(m.SequenceEntries[2].BindingSiteTargetIndex).Should(Equal(7))
						Ω(m.SequenceEntries[2].MatchingBitmask).Should(BeEquivalentTo(0b0100))
						Ω(m.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b0111))
						Ω(m.Fitness).Should(Equal(11.0))
						Ω(m.Winner).Should(BeFalse())

						didRecombine = m.RecombineDiploid(p, fitnessLookup, additionalSeqEnt, r, 3, 18, bindingSiteTarget1, seqParentA, seqParentB)
						Ω(didRecombine).Should(BeTrue())
						Ω(additionalSeqEnt).Should(Equal(m.SequenceEntries[3]))
						Ω(m.SequenceEntries[3].Sequence).Should(Equal(S("TTTTTTTTTTTTTTTTGGTT")))
						Ω(m.SequenceEntries[3].BindingSiteTargetIndex).Should(Equal(17))
						Ω(m.SequenceEntries[2].MatchingBitmask).Should(BeEquivalentTo(0b0100))
						Ω(m.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b1111))
						Ω(m.Fitness).Should(Equal(12.0))
						Ω(m.Winner).Should(BeTrue())
					})
				})

				Context("and we have messed with it and there is no more match", func() {
					It("correctly adjusts the bitmasks and fitness", func() {
						didRecombine := m.RecombineDiploid(p, fitnessLookup, recombinedSeqEnt, r, 2, 9, bindingSiteTarget1, seqParentA, seqParentB)
						Ω(didRecombine).Should(BeTrue())
						Ω(recombinedSeqEnt).Should(Equal(m.SequenceEntries[2]))
						Ω(m.SequenceEntries[2].Sequence).Should(Equal(S("GGGGGGGGTAAAAAAAATTT")))
						Ω(m.SequenceEntries[2].BindingSiteTargetIndex).Should(Equal(-1))
						Ω(m.SequenceEntries[2].MatchingBitmask).Should(BeEquivalentTo(0b0000))
						Ω(m.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b0011))
						Ω(m.Fitness).Should(Equal(11.0))
						Ω(m.Winner).Should(BeFalse())
					})
				})

				Context("and we have messed with it but there's a match further downstream", func() {
					BeforeEach(func() {
						seqParentA.Sequence = S("AAAAAAAAAAAAAAAAAGTT")
					})

					It("correctly adjusts the bitmasks and fitness", func() {
						didRecombine := m.RecombineDiploid(p, fitnessLookup, recombinedSeqEnt, r, 2, 9, bindingSiteTarget1, seqParentA, seqParentB)
						Ω(didRecombine).Should(BeTrue())
						Ω(recombinedSeqEnt).Should(Equal(m.SequenceEntries[2]))
						Ω(m.SequenceEntries[2].Sequence).Should(Equal(S("GGGGGGGGTAAAAAAAAGTT")))
						Ω(m.SequenceEntries[2].BindingSiteTargetIndex).Should(Equal(17))
						Ω(m.SequenceEntries[2].MatchingBitmask).Should(BeEquivalentTo(0b0100))
						Ω(m.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b0111))
						Ω(m.Fitness).Should(Equal(11.0))
						Ω(m.Winner).Should(BeFalse())
					})
				})
			})

			Context("when the binding site target was previously present in seq2", func() {
				BeforeEach(func() {
					seq0A.Sequence = S("AACAAAAAAAAAAAAAAAAA")
					seq0B.Sequence = S("AACAAAAAAAAAAAAAAAAA")
					seq1A.Sequence = S("GGGGGGGGGGGCGTGGGGGG")
					seq1B.Sequence = S("TTTTTTTTTTTTTTTTTTTT")
					seqParentA.Sequence = S("AAAAAAAAAAAAGTTAAAAA")
					seqParentB.Sequence = S("CCCCCCCCCCCCCCCCCCCC")
				})

				Context("and we haven't messed with it", func() {
					It("preserves it", func() {
						didRecombine := m.RecombineDiploid(p, fitnessLookup, recombinedSeqEnt, r, 2, 2, bindingSiteTarget1, seqParentA, seqParentB)
						Ω(didRecombine).Should(BeTrue())
						Ω(recombinedSeqEnt).Should(Equal(m.SequenceEntries[2]))
						Ω(m.SequenceEntries[2].Sequence).Should(Equal(S("GGAAAAAAAAAAGTTAAAAA")))
						Ω(m.SequenceEntries[2].BindingSiteTargetIndex).Should(Equal(12))
						Ω(m.SequenceEntries[2].MatchingBitmask).Should(BeEquivalentTo(0b0100))
						Ω(m.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b0111))
						Ω(m.Fitness).Should(Equal(11.0))
						Ω(m.Winner).Should(BeFalse())
					})
				})

				Context("and we have messed with it but there is still a match", func() {
					It("correctly adjusts the bitmasks and fitness", func() {
						didRecombine := m.RecombineDiploid(p, fitnessLookup, recombinedSeqEnt, r, 2, 13, bindingSiteTarget1, seqParentA, seqParentB)
						Ω(didRecombine).Should(BeTrue())
						Ω(recombinedSeqEnt).Should(Equal(m.SequenceEntries[2]))
						Ω(m.SequenceEntries[2].Sequence).Should(Equal(S("GGGGGGGGGGGCGTTAAAAA")))
						Ω(m.SequenceEntries[2].BindingSiteTargetIndex).Should(Equal(12))
						Ω(m.SequenceEntries[2].MatchingBitmask).Should(BeEquivalentTo(0b0100))
						Ω(m.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b0111))
						Ω(m.Fitness).Should(Equal(11.0))
						Ω(m.Winner).Should(BeFalse())
					})
				})

				Context("and we have messed with it and there is no more match", func() {
					It("correctly adjusts the bitmasks and fitness", func() {
						didRecombine := m.RecombineDiploid(p, fitnessLookup, recombinedSeqEnt, r, 2, 15, bindingSiteTarget1, seqParentA, seqParentB)
						Ω(didRecombine).Should(BeTrue())
						Ω(recombinedSeqEnt).Should(Equal(m.SequenceEntries[2]))
						Ω(m.SequenceEntries[2].Sequence).Should(Equal(S("GGGGGGGGGGGCGTGAAAAA")))
						Ω(m.SequenceEntries[2].BindingSiteTargetIndex).Should(Equal(-1))
						Ω(m.SequenceEntries[2].MatchingBitmask).Should(BeEquivalentTo(0b0000))
						Ω(m.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b0011))
						Ω(m.Fitness).Should(Equal(11.0))
						Ω(m.Winner).Should(BeFalse())
					})
				})

				Context("and we have messed with it but there's a match further downstream", func() {
					BeforeEach(func() {
						seqParentA.Sequence = S("AAAAAAAAAAAAGTTAAATT")
					})

					It("correctly adjusts the bitmasks and fitness", func() {
						didRecombine := m.RecombineDiploid(p, fitnessLookup, recombinedSeqEnt, r, 2, 18, bindingSiteTarget1, seqParentA, seqParentB)
						Ω(didRecombine).Should(BeTrue())
						Ω(recombinedSeqEnt).Should(Equal(m.SequenceEntries[2]))
						Ω(m.SequenceEntries[2].Sequence).Should(Equal(S("GGGGGGGGGGGCGTGGGGTT")))
						Ω(m.SequenceEntries[2].BindingSiteTargetIndex).Should(Equal(17))
						Ω(m.SequenceEntries[2].MatchingBitmask).Should(BeEquivalentTo(0b0100))
						Ω(m.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b0111))
						Ω(m.Fitness).Should(Equal(11.0))
						Ω(m.Winner).Should(BeFalse())
					})
				})
			})

			Context("when the binding site target was not present in either seq1 or seq2", func() {
				BeforeEach(func() {
					seq0A.Sequence = S("AACAAAAAAAAAAAAAAAAA")
					seq0B.Sequence = S("AACAAAAAAAAAAAAAAAAA")
					seq1A.Sequence = S("TTTTTTTTTTTTTTTTTTTT")
					seq1B.Sequence = S("GGGGGGGGGGGGGGGGGGGG") //swapped these to add some more coverage of the odd/even sequence distinction
					seqParentA.Sequence = S("TTTTTTTTTTTTTTTTTTTT")
					seqParentB.Sequence = S("CCCCCCCCCCCCCCCCCCCC")
				})

				Context("and the combination of seq1 and seq2 creates a binding site", func() {
					It("correctly adjusts the bitmasks and fitness", func() {
						didRecombine := m.RecombineDiploid(p, fitnessLookup, recombinedSeqEnt, r, 3, 10, bindingSiteTarget1, seqParentA, seqParentB)
						Ω(didRecombine).Should(BeTrue())
						Ω(recombinedSeqEnt).Should(Equal(m.SequenceEntries[3]))
						Ω(m.SequenceEntries[3].Sequence).Should(Equal(S("GGGGGGGGGGTTTTTTTTTT")))
						Ω(m.SequenceEntries[3].BindingSiteTargetIndex).Should(Equal(9))
						Ω(m.SequenceEntries[3].MatchingBitmask).Should(BeEquivalentTo(0b0100))
						Ω(m.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b1011))
						Ω(m.Fitness).Should(Equal(11.0))
						Ω(m.Winner).Should(BeFalse())
					})
				})

				Context("and the combination of seq1 and seq2 does not create a binding site", func() {
					BeforeEach(func() {
						seqParentA.BankIndex = seq1B.BankIndex //cheat and force the selection of seqParentB
					})
					It("correctly adjusts the bitmasks and fitness", func() {
						didRecombine := m.RecombineDiploid(p, fitnessLookup, recombinedSeqEnt, r, 3, 10, bindingSiteTarget1, seqParentA, seqParentB)
						Ω(didRecombine).Should(BeTrue())
						Ω(recombinedSeqEnt).Should(Equal(m.SequenceEntries[3]))
						Ω(m.SequenceEntries[3].Sequence).Should(Equal(S("GGGGGGGGGGCCCCCCCCCC")))
						Ω(m.SequenceEntries[3].BindingSiteTargetIndex).Should(Equal(-1))
						Ω(m.SequenceEntries[3].MatchingBitmask).Should(BeEquivalentTo(0b0000))
						Ω(m.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b0011))
						Ω(m.Fitness).Should(Equal(11.0))
						Ω(m.Winner).Should(BeFalse())
					})
				})
			})
		})

		When("DiploidRecombinationStochasticityFull", MustPassRepeatedly(1000), func() {
			BeforeEach(func() {
				p = p.WithDiploidRecombinationStochasticity(population.DiploidRecombinationStochasticityFull)
			})

			Context("when all sequences are the same", func() {
				BeforeEach(func() {
					seq0A.Sequence = S("AACAAAAAAAAAAAAAAAAA")
					seq0B.Sequence = S("AACAAAAAAAAAAAAAAAAA")
					seq1A.Sequence = S("ACATCGTGACTATTACGATA")
					seq1B.Sequence = S("GGGGGGGGGGGGGGGGGGGG") //swapped these to add some more coverage of the odd/even sequence distinction
				})

				It("stochastically recombines", func() {
					iNuc := r.Intn(20)
					didRecombine := m.RecombineDiploid(p, fitnessLookup, recombinedSeqEnt, r, 2, iNuc, bindingSiteTarget1, seq1A, seq1A)
					Ω(didRecombine).Should(BeTrue())
					Ω(recombinedSeqEnt).Should(Equal(m.SequenceEntries[2]))

					seq1Component := recombinedSeqEnt.Sequence[:iNuc]
					seq2Component := recombinedSeqEnt.Sequence[iNuc:]
					Ω(seq1A.Sequence.String()).Should(ContainSubstring(seq1Component.String()))
					Ω(seq1A.Sequence.String()).Should(ContainSubstring(seq2Component.String()))

					if recombinedSeqEnt.Sequence.ContainsSubsequence(bindingSiteTarget1) {
						Ω(recombinedSeqEnt.BindingSiteTargetIndex).Should(BeNumerically(">=", 0))
						Ω(m.SequenceEntries[2].MatchingBitmask).Should(BeEquivalentTo(0b0100))
						Ω(m.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b0111))
					} else {
						Ω(recombinedSeqEnt.BindingSiteTargetIndex).Should(Equal(-1))
						Ω(m.SequenceEntries[2].MatchingBitmask).Should(BeEquivalentTo(0b0000))
						Ω(m.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b0011))
					}
				})
			})

			Context("when parentSeqA or parentSeqB are different", func() {
				BeforeEach(func() {
					seq0A.Sequence = S("AACAAAAAAAAAAAAAAAAA")
					seq0B.Sequence = S("AACAAAAAAAAAAAAAAAAA")
					seq1A.Sequence = S("GGGGGGGGGGGGGGGGGGGG")
					seq1B.Sequence = S("TTTTTTTTTTTTTTTTTTTT")
					seqParentA.Sequence = S("ACAGACATTACAGACTATTG")
					seqParentB.Sequence = S("CCCCCCCCCCCCCCCCCCCC")
				})

				It("stochastically recombines with parentSeqA if its different", func() {
					iNuc := r.Intn(20)
					didRecombine := m.RecombineDiploid(p, fitnessLookup, recombinedSeqEnt, r, 2, iNuc, bindingSiteTarget1, seqParentA, seqParentB) //A always wins if both are different
					Ω(didRecombine).Should(BeTrue())
					Ω(recombinedSeqEnt).Should(Equal(m.SequenceEntries[2]))

					seq1Component := recombinedSeqEnt.Sequence[:iNuc]
					seq2Component := recombinedSeqEnt.Sequence[iNuc:]
					Ω(seq1A.Sequence.String()).Should(ContainSubstring(seq1Component.String()))
					Ω(seqParentA.Sequence.String()).Should(ContainSubstring(seq2Component.String()))

					if recombinedSeqEnt.Sequence.ContainsSubsequence(bindingSiteTarget1) {
						Ω(recombinedSeqEnt.BindingSiteTargetIndex).Should(BeNumerically(">=", 0))
						Ω(m.SequenceEntries[2].MatchingBitmask).Should(BeEquivalentTo(0b0100))
						Ω(m.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b0111))
					} else {
						Ω(recombinedSeqEnt.BindingSiteTargetIndex).Should(Equal(-1))
						Ω(m.SequenceEntries[2].MatchingBitmask).Should(BeEquivalentTo(0b0000))
						Ω(m.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b0011))
					}
				})

				It("stochastically recombines with parentSeqB if its different", func() {
					iNuc := r.Intn(20)
					didRecombine := m.RecombineDiploid(p, fitnessLookup, recombinedSeqEnt, r, 2, iNuc, bindingSiteTarget1, seq1A, seqParentA) //B (for which we're passing in seqParentA - just roll with it) - will always win since it's different and A is the same
					Ω(didRecombine).Should(BeTrue())
					Ω(recombinedSeqEnt).Should(Equal(m.SequenceEntries[2]))

					seq1Component := recombinedSeqEnt.Sequence[:iNuc]
					seq2Component := recombinedSeqEnt.Sequence[iNuc:]
					Ω(seq1A.Sequence.String()).Should(ContainSubstring(seq1Component.String()))
					Ω(seqParentA.Sequence.String()).Should(ContainSubstring(seq2Component.String()))

					if recombinedSeqEnt.Sequence.ContainsSubsequence(bindingSiteTarget1) {
						Ω(recombinedSeqEnt.BindingSiteTargetIndex).Should(BeNumerically(">=", 0))
						Ω(m.SequenceEntries[2].MatchingBitmask).Should(BeEquivalentTo(0b0100))
						Ω(m.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b0111))
					} else {
						Ω(recombinedSeqEnt.BindingSiteTargetIndex).Should(Equal(-1))
						Ω(m.SequenceEntries[2].MatchingBitmask).Should(BeEquivalentTo(0b0000))
						Ω(m.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b0011))
					}
				})
			})
		})

		When("DiploidRecombinationStochasticityAnchored", func() {
			BeforeEach(func() {
				p = p.WithDiploidRecombinationStochasticity(population.DiploidRecombinationStochasticityAnchored)
			})

			Context("when all sequences are the same", func() {
				BeforeEach(func() {
					seq0A.Sequence = S("AACAAAAAAAAAAAAAAAAA")
					seq0B.Sequence = S("AACAAAAAAAAAAAAAAAAA")
					seq1A.Sequence = S("ACATCGTGACTATTACGATA")
					seq1B.Sequence = S("GGGGGGGGGGGGGGGGGGGG") //swapped these to add some more coverage of the odd/even sequence distinction
				})

				It("stochastically recombines - but ensures seq2 is anchored", func() {
					iNuc := r.Intn(20)
					didRecombine := m.RecombineDiploid(p, fitnessLookup, recombinedSeqEnt, r, 2, iNuc, bindingSiteTarget1, seq1A, seq1A)
					Ω(didRecombine).Should(BeTrue())
					Ω(recombinedSeqEnt).Should(Equal(m.SequenceEntries[2]))

					seq1Component := recombinedSeqEnt.Sequence[:iNuc]
					seq2Component := recombinedSeqEnt.Sequence[iNuc:]
					Ω(seq1A.Sequence.String()).Should(ContainSubstring(seq1Component.String()))
					Ω(seq1A.Sequence.String()).Should(HaveSuffix(seq2Component.String()))

					if recombinedSeqEnt.Sequence.ContainsSubsequence(bindingSiteTarget1) {
						Ω(recombinedSeqEnt.BindingSiteTargetIndex).Should(BeNumerically(">=", 0))
						Ω(m.SequenceEntries[2].MatchingBitmask).Should(BeEquivalentTo(0b0100))
						Ω(m.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b0111))
					} else {
						Ω(recombinedSeqEnt.BindingSiteTargetIndex).Should(Equal(-1))
						Ω(m.SequenceEntries[2].MatchingBitmask).Should(BeEquivalentTo(0b0000))
						Ω(m.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b0011))
					}
				})
			})

			Context("when parentSeqA or parentSeqB are different", func() {
				BeforeEach(func() {
					seq0A.Sequence = S("AACAAAAAAAAAAAAAAAAA")
					seq0B.Sequence = S("AACAAAAAAAAAAAAAAAAA")
					seq1A.Sequence = S("GGGGGGGGGGGGGGGGGGGG")
					seq1B.Sequence = S("TTTTTTTTTTTTTTTTTTTT")
					seqParentA.Sequence = S("ACAGACATTACAGACTATTG")
					seqParentB.Sequence = S("CCCCCCCCCCCCCCCCCCCC")
				})

				It("stochastically recombines with parentSeqA if its different - and ensures seq2 is anchored", func() {
					iNuc := r.Intn(20)
					didRecombine := m.RecombineDiploid(p, fitnessLookup, recombinedSeqEnt, r, 2, iNuc, bindingSiteTarget1, seqParentA, seqParentB) //A always wins if both are different
					Ω(didRecombine).Should(BeTrue())
					Ω(recombinedSeqEnt).Should(Equal(m.SequenceEntries[2]))

					seq1Component := recombinedSeqEnt.Sequence[:iNuc]
					seq2Component := recombinedSeqEnt.Sequence[iNuc:]
					Ω(seq1A.Sequence.String()).Should(ContainSubstring(seq1Component.String()))
					Ω(seqParentA.Sequence.String()).Should(HaveSuffix(seq2Component.String()))

					if recombinedSeqEnt.Sequence.ContainsSubsequence(bindingSiteTarget1) {
						Ω(recombinedSeqEnt.BindingSiteTargetIndex).Should(BeNumerically(">=", 0))
						Ω(m.SequenceEntries[2].MatchingBitmask).Should(BeEquivalentTo(0b0100))
						Ω(m.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b0111))
					} else {
						Ω(recombinedSeqEnt.BindingSiteTargetIndex).Should(Equal(-1))
						Ω(m.SequenceEntries[2].MatchingBitmask).Should(BeEquivalentTo(0b0000))
						Ω(m.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b0011))
					}
				})

				It("stochastically recombines with parentSeqB if its different - and ensures seq2 is anchored", func() {
					iNuc := r.Intn(20)
					didRecombine := m.RecombineDiploid(p, fitnessLookup, recombinedSeqEnt, r, 2, iNuc, bindingSiteTarget1, seq1A, seqParentA) //B (for which we're passing in seqParentA - just roll with it) - will always win since it's different and A is the same
					Ω(didRecombine).Should(BeTrue())
					Ω(recombinedSeqEnt).Should(Equal(m.SequenceEntries[2]))

					seq1Component := recombinedSeqEnt.Sequence[:iNuc]
					seq2Component := recombinedSeqEnt.Sequence[iNuc:]
					Ω(seq1A.Sequence.String()).Should(ContainSubstring(seq1Component.String()))
					Ω(seqParentA.Sequence.String()).Should(HaveSuffix(seq2Component.String()))

					if recombinedSeqEnt.Sequence.ContainsSubsequence(bindingSiteTarget1) {
						Ω(recombinedSeqEnt.BindingSiteTargetIndex).Should(BeNumerically(">=", 0))
						Ω(m.SequenceEntries[2].MatchingBitmask).Should(BeEquivalentTo(0b0100))
						Ω(m.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b0111))
					} else {
						Ω(recombinedSeqEnt.BindingSiteTargetIndex).Should(Equal(-1))
						Ω(m.SequenceEntries[2].MatchingBitmask).Should(BeEquivalentTo(0b0000))
						Ω(m.MatchingSequenceEntriesBitmask).Should(BeEquivalentTo(0b0011))
					}
				})
			})
		})
	})

	Describe("NextMultinomialSamplingForDiploid", func() {
		It("should keep track of things correctly as it progresses", func() {
			seed := uint64(GinkgoRandomSeed())

			var p *population.Population
			for attempt := 0; attempt < 5; attempt++ {
				AddReportEntry("Attempt", attempt, ReportEntryVisibilityFailureOrVerbose)
				AddReportEntry("Seed", seed+uint64(attempt), ReportEntryVisibilityFailureOrVerbose)
				p = population.NewPopulation(population.DefaultPopulationParameters().
					WithGenerationMethod(population.GenerationMethodMultinomialSampling).
					WithSeed(seed + uint64(attempt)).
					WithDiploidPopulation().
					WithDiploidExpression(population.DiploidExpressionDominant).
					WithDiploidRecombinationStochasticity(population.DiploidRecombinationStochasticityFull).
					WithPopulationSize(1000).
					WithMutationRate(1e-7).
					WithDiploidRecombinationRate(1e-4).
					WithNumRegulatoryRegions(2).
					WithAllowBindingSiteInInitialSequence(false).
					WithBindingSiteSize(3).
					WithRegulatoryRegionSize(20).
					WithBaseFitnessLevel(1).
					WithFitnessGainPerRegulatoryRegion(10))

				matchingBitmaskForIregion := map[int]uint64{
					0: 0b0001,
					1: 0b0001,
					2: 0b0100,
					3: 0b0100,
				}
				i := 0
				for i = 0; i < 2000; i++ {
					p.NextMultinomialSamplingForDiploid()
					numWinners := 0
					fitnessCounts := map[float64]int{}
					for _, member := range p.Members {
						expectedBitmask := uint64(0)
						for iRegion := 0; iRegion < 4; iRegion++ {
							idx := member.SequenceEntries[iRegion].Sequence.SubsequenceIndex(p.BindingSiteTargets[iRegion/2])
							if idx == -1 {
								Ω(member.SequenceEntries[iRegion].BindingSiteTargetIndex).Should(Equal(-1))
							} else {
								Ω(member.SequenceEntries[iRegion].BindingSiteTargetIndex).ShouldNot(Equal(-1))
								Ω(member.SequenceEntries[iRegion].Sequence[member.SequenceEntries[iRegion].BindingSiteTargetIndex : member.SequenceEntries[iRegion].BindingSiteTargetIndex+3]).Should(Equal(p.BindingSiteTargets[iRegion/2])) //note that the index need not be identical as there may be a match elsewhere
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

	Describe("NextMultinomialDeltaForDiploid", func() {
		It("should keep track of things correctly as it progresses", func() {
			seed := uint64(GinkgoRandomSeed())

			var p *population.Population
			for attempt := 0; attempt < 5; attempt++ {
				AddReportEntry("Attempt", attempt, ReportEntryVisibilityFailureOrVerbose)
				AddReportEntry("Seed", seed+uint64(attempt), ReportEntryVisibilityFailureOrVerbose)
				p = population.NewPopulation(population.DefaultPopulationParameters().
					WithGenerationMethod(population.GenerationMethodMultinomialDelta).
					WithSeed(seed + uint64(attempt)).
					WithDiploidPopulation().
					WithDiploidExpression(population.DiploidExpressionDominant).
					WithDiploidRecombinationStochasticity(population.DiploidRecombinationStochasticityFull).
					WithPopulationSize(1000).
					WithMutationRate(1e-7).
					WithDiploidRecombinationRate(1e-4).
					WithNumRegulatoryRegions(2).
					WithAllowBindingSiteInInitialSequence(false).
					WithBindingSiteSize(3).
					WithRegulatoryRegionSize(20).
					WithBaseFitnessLevel(1).
					WithFitnessGainPerRegulatoryRegion(10))

				matchingBitmaskForIregion := map[int]uint64{
					0: 0b0001,
					1: 0b0001,
					2: 0b0100,
					3: 0b0100,
				}
				i := 0
				for i = 0; i < 2000; i++ {
					p.NextMultinomialDeltaForDiploid()
					numWinners := 0
					fitnessCounts := map[float64]int{}
					for _, member := range p.Members {
						expectedBitmask := uint64(0)
						for iRegion := 0; iRegion < 4; iRegion++ {
							idx := member.SequenceEntries[iRegion].Sequence.SubsequenceIndex(p.BindingSiteTargets[iRegion/2])
							if idx == -1 {
								Ω(member.SequenceEntries[iRegion].BindingSiteTargetIndex).Should(Equal(-1))
							} else {
								Ω(member.SequenceEntries[iRegion].BindingSiteTargetIndex).ShouldNot(Equal(-1))
								Ω(member.SequenceEntries[iRegion].Sequence[member.SequenceEntries[iRegion].BindingSiteTargetIndex : member.SequenceEntries[iRegion].BindingSiteTargetIndex+3]).Should(Equal(p.BindingSiteTargets[iRegion/2])) //note that the index need not be identical as there may be a match elsewhere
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
					p.Generation++
				}
				AddReportEntry("Mini-report", fmt.Sprintf("Attempt %d: %d winners after %d generations", attempt, p.NumWinners, i), ReportEntryVisibilityFailureOrVerbose)
				if p.NumWinners == len(p.Members) {
					break
				}
			}
			Ω(p.NumWinners).Should(Equal(len(p.Members)))
		})
	})
})
