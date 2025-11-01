package population_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/onsi/godot/population"
	. "github.com/onsi/godot/testhelpers"
)

var _ = Describe("SequenceEntry Banking", func() {
	Describe("The SequenceEntry", func() {
		When("making a new SequenceEntry", func() {
			It("allocates a sequence of appropriate size, sets the matching BankIndex and has appropriate defaults for the binding site bookeeping mechanisms", func() {
				seqEnt := population.NewSequenceEntry(100, 10)
				Ω(seqEnt.Sequence).Should(HaveLen(100))
				Ω(seqEnt.BindingSiteTargetIndex).Should(Equal(-1))
				Ω(seqEnt.BankIndex).Should(Equal(10))
				Ω(seqEnt.MatchingBitmask).Should(Equal(uint64(0)))
			})
		})
	})

	Describe("The SequenceBank", func() {
		var sb *population.SequenceBank
		var N int

		BeforeEach(func() {
			N = 10
			sb = population.NewSequenceBank(N, 5)
		})

		It("can provide up to N Sequence Entries", func() {
			for i := 0; i < N; i++ {
				seq := sb.Next()
				Ω(seq).ShouldNot(BeNil())
				Ω(seq.Sequence).Should(HaveLen(5))
				Ω(seq.BankIndex).Should(Equal(9 - i))
			}
			Ω(sb.Next()).Should(BeNil())
		})

		It("allows the user to free a previously allocated sequence", func() {
			seqEnts := []*population.SequenceEntry{}
			for i := 0; i < N; i++ {
				seq := sb.Next()
				Ω(seq).ShouldNot(BeNil())
				seqEnts = append(seqEnts, seq)
			}

			Ω(sb.Next()).Should(BeNil())

			sb.Free(seqEnts[3])
			seq := sb.Next()
			Ω(seq).Should(Equal(seqEnts[3]))

			Ω(sb.Next()).Should(BeNil())

			sb.Free(seqEnts[3])
			sb.Free(seqEnts[4])
			sb.Free(seqEnts[5])

			newSeqEnts := []*population.SequenceEntry{}

			for i := 0; i < 3; i++ {
				newSeqEnts = append(newSeqEnts, sb.Next())
			}

			Ω(newSeqEnts).Should(ConsistOf(seqEnts[3], seqEnts[4], seqEnts[5]))

			Ω(sb.Next()).Should(BeNil())
		})

		It("can reclaim space when passed a tally of consumers", func() {
			members := population.Members{}
			for i := 0; i < N; i += 2 {
				members = append(members, M(sb.Next(), sb.Next()))
			}

			Ω(sb.Next()).Should(BeNil())

			// all are still in use
			sb.ReclaimSequenceBankSpace(members[:2], members[2:N/2])
			Ω(sb.Next()).Should(BeNil())

			freeIdx := members[0].SequenceEntries[0].BankIndex
			members[0].SequenceEntries[0] = members[0].SequenceEntries[1] // this should free up freeIdx

			sb.ReclaimSequenceBankSpace(members[:3], members[3:N/2])
			members[0].SequenceEntries[0] = sb.Next()
			Ω(members[0].SequenceEntries[0].BankIndex).Should(Equal(freeIdx))
			Ω(sb.Next()).Should(BeNil())

			sb.ReclaimSequenceBankSpace(members[:3])
			for i := 3 * 2; i < N; i++ {
				Ω(sb.Next()).ShouldNot(BeNil())
			}
			Ω(sb.Next()).Should(BeNil())
		})

		It("can persist and reload", func() {
			seq := sb.Next()
			seq.Sequence = S("AAAAA")
			checkSeq := sb.Next()
			checkSeq.Sequence = S("CCCCC")
			checkSeq.BindingSiteTargetIndex = 2
			checkSeq.MatchingBitmask = 1
			seq = sb.Next()
			seq.Sequence = S("GGGGG")

			persisted := sb.Persist()
			sb = population.FromPersistedSequenceBank(persisted)

			for i := 3; i < N; i++ {
				seq = sb.Next()
				Ω(seq.Sequence).Should(HaveLen(5))
				Ω(seq.BindingSiteTargetIndex).Should(Equal(-1))
				Ω(seq.MatchingBitmask).Should(BeEquivalentTo(0))
			}
			Ω(sb.Next()).Should(BeNil())

			// this test relies on the implementation details a bit
			// we know that Free simply pops the bank index back onto the stack
			// when we next retrieve it it should have the expected sequence thereby proving we
			// survived the round trip
			sb.Free(checkSeq)
			seq = sb.Next()
			Ω(seq.Sequence).Should(Equal(S("CCCCC")))
			Ω(seq.BindingSiteTargetIndex).Should(Equal(2))
			Ω(seq.MatchingBitmask).Should(BeEquivalentTo(1))
		})

		Describe("NextAndReclaimIfNecessary", func() {
			BeforeEach(func() {
				N = 20
				sb = population.NewSequenceBank(N, 100)
			})

			It("can return next, reclaiming if necesssary, and succeeds if there is enough space", func() {
				members := population.Members{}
				for i := 0; i < N-2; i += 2 {
					members = append(members, M(sb.Next(), sb.Next()))
				}

				//we've got two left
				a := sb.NextAndReclaimIfNecessary(members[:3], members[3:N/2-1])
				Ω(a).ShouldNot(BeNil())
				b := sb.NextAndReclaimIfNecessary(members)
				Ω(b).ShouldNot(BeNil())

				//at this point we're out
				Ω(sb.Next()).Should(BeNil())

				//but have those two to reclaim since we never assigned them to members
				Ω(sb.NextAndReclaimIfNecessary(members[:3], members[3:N/2-1])).Should(Equal(a))
				Ω(sb.NextAndReclaimIfNecessary(members)).Should(Equal(b))
			})

			It("can return next, reclaiming if necesssary, and panics if there is not enough space", func() {
				members := population.Members{}
				for i := 0; i < N; i += 2 {
					members = append(members, M(sb.NextAndReclaimIfNecessary(members), sb.NextAndReclaimIfNecessary(members)))
				}

				Ω(func() {
					sb.NextAndReclaimIfNecessary(members)
				}).Should(PanicWith("out of sequence bank space"))
			})
		})
	})
})
