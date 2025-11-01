package sequence_test

import (
	"fmt"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/onsi/godot/rand"
	"github.com/onsi/godot/sequence"
	. "github.com/onsi/godot/testhelpers"
)

var _ = Describe("Sequences", func() {
	var r rand.Rand

	BeforeEach(func() {
		r = rand.NewFastRand(uint64(GinkgoRandomSeed() + int64(CurrentSpecReport().NumAttempts)))
	})

	Describe("generating random sequences", func() {
		It("generates a sequence of the specified length", func() {
			Ω(sequence.GenerateRandomSequence(r, 10)).Should(HaveLen(10))
		})

		It("generates random sequences", func() {
			a := sequence.GenerateRandomSequence(r, 20)
			b := sequence.GenerateRandomSequence(r, 20)
			Ω(a).ShouldNot(Equal(b))
		}, MustPassRepeatedly(10))
	})

	Describe("cloning a sequence", func() {
		It("generates a copy of hte sequence", func() {
			seq := sequence.GenerateRandomSequence(r, 20)
			clone := seq.Clone()
			Ω(clone).Should(Equal(seq))
			seq[0] = (seq[0] + 1) % 4
			Ω(clone).ShouldNot(Equal(seq))
		})
	})

	Describe("cloning and mutating", func() {
		It("returns takes a destination sequence and copies into it, changing the specified nucleotide", func() {
			a := sequence.GenerateRandomSequence(r, 20)
			b := make(sequence.Sequence, 20)
			target := r.Intn(20)
			output := a.CloneAndMutate(b, r, target)
			Ω(output).Should(Equal(b))
			Ω(a[:target]).Should(Equal(b[:target]))
			Ω(a[target]).ShouldNot(Equal(b[target]))
			Ω(a[target+1:]).Should(Equal(b[target+1:]))
		}, MustPassRepeatedly(10))
	})

	Describe("looking for subsequences", func() {
		DescribeTable("ContainsSubsequence", func(sequence string, subsequence string, expected bool) {
			Ω(S(sequence).ContainsSubsequence(S(subsequence))).Should(Equal(expected))
		},
			Entry(nil, "AAGTGCACGGTAACCCCTC", "AAGTGCA", true),
			Entry(nil, "AAAAG", "AAAG", true),
			Entry(nil, "AAGTGCACGGTAACCCCTC", "CACGGT", true),
			Entry(nil, "AAGTGCACGGTAACCCCTC", "AACCCCT", true),
			Entry(nil, "AAGTGCACGGTAACCCCTC", "AAA", false),
			Entry(nil, "AAGTGCACGGTAACCCCTC", "ACT", false),
			Entry(nil, "AAGTGCACGGTAACCCCTC", "", true),
			Entry(nil, "AAGTGCACGGTAACCCCTC", "AAGTGCACGGTAACCCCTCA", false),
			Entry(nil, "AAGTGCACGGTAACCCCTC", "AGTG", true),
			Entry(nil, "", "", true),
			Entry(nil, "", "ACG", false),
		)

		DescribeTable("ContainsSubsequenceDN", func(delta int, sequence string, subsequence string, expected bool) {
			Ω(S(sequence).ContainsSubsequenceDN(S(subsequence), delta)).Should(Equal(expected))
		},
			Entry(nil, 1, "AAGTGCACGGTAACCCCTC", "AAGTGCA", true),
			Entry(nil, 1, "AAAAG", "GAAAG", true),
			Entry(nil, 1, "AAGTGCACGGTAACCCCTC", "AAGAGCA", true),
			Entry(nil, 1, "AAGTGCACGGTAACCCCTC", "AAGTGCC", true),
			Entry(nil, 1, "AAGTGCACGGTAACCCCTC", "TAGTGCA", true),
			Entry(nil, 1, "AAGTGCACGGTAACCCCTC", "CCCGTC", true),
			Entry(nil, 1, "AAGTGCACGGTAACCCCTC", "ATGTGCG", false),
			Entry(nil, 1, "AAGTGCACGGTAACCCCTC", "AAGTGCACGGTAACCCCTC", true),
			Entry(nil, 1, "AAGTGCACGGTAACCCCTC", "AAGTGCACGGTAACCCCTA", true),
			Entry(nil, 1, "AAGTGCACGGTAACCCCTC", "AAGTGCACGTTAACCCCTC", true),
			Entry(nil, 1, "AAGTGCACGGTAACCCCTC", "AAGTGCACGTTAACCGCTC", false),
			Entry(nil, 1, "A", "ATGTGCG", false),
			Entry(nil, 1, "", "ATGTGCG", false),
			Entry(nil, 1, "AAGTGCACGGTAACCCCTC", "", true),
			Entry(nil, 1, "AAGTGCACGGTAACCCCTC", "AAGTGCACGGTAACCCCTCA", false),
			Entry(nil, 2, "AAAAG", "GAGAG", true),
			Entry(nil, 2, "AAAAG", "GTGAG", false),
		)

		Describe("ContainsSubsequenceAroundIndex", func() {
			It("should correctly identify subsequences", func() {
				r := rand.NewFastRand(uint64(GinkgoRandomSeed()))
				sLen := 30
				ssLen := 10
				//we'll do a fuzz-testing approach here
				for i := 0; i < 100_000; i++ {
					var s, ss sequence.Sequence
					ss = make(sequence.Sequence, ssLen)
					var ssIdx, mutantIdx int
					// we're gonna keep trying until we generate a sequence and a random subsequence that isn't already in the sequence but is one away at some known index
					for {
						s = sequence.GenerateRandomSequence(r, sLen)
						ssIdx = rand.OneInt(r, uint16(sLen-ssLen+1))
						copy(ss, s[ssIdx:ssIdx+ssLen])
						mutantIdx = rand.OneInt(r, uint16(ssLen))
						ss[mutantIdx] = (ss[mutantIdx] + sequence.Nucleotide((rand.OneInt(r, 3)))) % 4
						if !s.ContainsSubsequence(ss) {
							break
						}
					}
					Ω(s.ContainsSubsequenceAroundIndex(ssIdx+mutantIdx, ss)).Should(BeFalse())
					s[ssIdx+mutantIdx] = ss[mutantIdx]
					Ω(s.ContainsSubsequenceAroundIndex(mutantIdx+ssIdx, ss)).Should(BeTrue(), fmt.Sprintf("%d - %d", i, GinkgoRandomSeed()))
				}
			})
		})
	})
})
