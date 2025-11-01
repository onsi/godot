package rand_test

import (
	"math"
	"sort"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/onsi/godot/rand"
)

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func chisq(bins []int) float64 {
	chisq := 0.0
	nBins := len(bins)
	samples := 0
	for _, bin := range bins {
		samples += bin
	}
	expected := float64(samples) / float64(nBins)
	for _, bin := range bins {
		chisq += float64((float64(bin)-expected)*(float64(bin)-expected)) / expected
	}
	return chisq / float64(nBins)
}

var _ = Describe("Rand", func() {
	var r rand.Rand
	BeforeEach(func() {
		r = rand.NewFastRand(uint64(GinkgoRandomSeed() + int64(CurrentSpecReport().NumAttempts)))
	})

	It("validates the multinomial", func() {
		N := 10_000

		Ω(rand.Multinomial(r, N, []float64{1.0})).Should(Equal([]int{N}))
		Ω(rand.Multinomial(r, N, []float64{0.0, 1.0, 0.0})).Should(Equal([]int{0, N, 0}))

		for i := 0; i < 100; i++ {
			n := rand.OneInt(r, 10) + 2
			p := make([]float64, n)
			totP := 0.0
			for j := 0; j < n; j++ {
				p[j] = r.Float64()
				totP += p[j]
			}
			for j := 0; j < n; j++ {
				p[j] /= totP
			}
			result := rand.Multinomial(r, N, p)
			Ω(len(result)).Should(Equal(n))
			sum := 0
			for _, r := range result {
				sum += r
			}
			Ω(sum).Should(Equal(N))
			chisq := 0.0
			for i, r := range result {
				//yes, yes if p[i] is zero this blows up, but that's gonna be rare tbh
				chisq += (float64(r) - p[i]*float64(N)) * (float64(r) - p[i]*float64(N)) / (p[i] * float64(N)) / float64(n)
			}
			Ω(chisq).Should(BeNumerically("<", 10))
		}

	}, MustPassRepeatedly(20))

	It("validates the Geometric algorithm", func() {
		N := 10_000

		for i := 0; i < 100; i++ {
			//get a random p parameter, but not too small otherwise we'll have massive arrays
			p := r.Float64()*0.999 + 0.001
			AddReportEntry("p", p, ReportEntryVisibilityFailureOrVerbose)
			// populate the expected distribution
			expected := []int{}
			for j := 1; j < 10000; j++ {
				e := float64(N) * p * math.Pow(1-p, float64(j-1))
				expected = append(expected, int(e))
			}
			actual := make([]int, len(expected))
			actualL1p := make([]int, len(expected))
			l1p := math.Log(1 - p)
			// populate the actual distribution
			numOverflow := 0
			for n := 0; n < N; n++ {
				result := rand.Geometric(r, p)
				if result < len(actual) {
					actual[result-1]++
				} else {
					numOverflow++
				}

				result = rand.GeometricL1p(r, l1p)
				if result < len(actualL1p) {
					actualL1p[result-1]++
				} else {
					numOverflow++
				}
			}
			chisq := 0.0
			chisqL1p := 0.0
			nSamples := 0
			for j := 0; j < len(expected); j++ {
				if expected[j] == 0 {
					continue
				}
				chisq += (float64(actual[j]) - float64(expected[j])) * (float64(actual[j]) - float64(expected[j])) / float64(expected[j])
				chisqL1p += (float64(actualL1p[j]) - float64(expected[j])) * (float64(actualL1p[j]) - float64(expected[j])) / float64(expected[j])
				nSamples++
			}
			chisq /= float64(nSamples - 1)
			chisqL1p /= float64(nSamples - 1)
			Ω(numOverflow).Should(BeNumerically("<", 10))
			Ω(chisq).Should(BeNumerically("<", 10.0))
			Ω(chisqL1p).Should(BeNumerically("<", 10.0))
		}
	})

	It("validates the OneInt algorithm", func() {
		N := 10_000_000
		lim := 10_000
		binWidth := lim / 100
		bins := make([]int, 100)

		m := lim
		M := 0

		for i := 0; i < N; i += 4 {
			a := rand.OneInt(r, uint16(lim))
			m = min(m, a)
			M = max(M, a)

			bins[a/binWidth]++
		}

		Ω(m).Should(Equal(0))
		Ω(M).Should(Equal(lim - 1))

		Ω(chisq(bins)).Should(BeNumerically("<", 2.0))
	}, MustPassRepeatedly(20))

	It("validates the FourInts algorithm", func() {
		N := 10_000_000
		lim := 10_000
		binWidth := lim / 100
		allBins := make([]int, 100)
		aBin := make([]int, 100)
		bBin := make([]int, 100)
		cBin := make([]int, 100)
		dBin := make([]int, 100)

		m := lim
		M := 0

		for i := 0; i < N; i += 4 {
			a, b, c, d := rand.FourInts(r, uint16(lim))
			m = min(m, a)
			m = min(m, b)
			m = min(m, c)
			m = min(m, d)
			M = max(M, a)
			M = max(M, b)
			M = max(M, c)
			M = max(M, d)

			allBins[a/binWidth]++
			allBins[b/binWidth]++
			allBins[c/binWidth]++
			allBins[d/binWidth]++

			aBin[a/binWidth]++
			bBin[b/binWidth]++
			cBin[c/binWidth]++
			dBin[d/binWidth]++
		}

		Ω(m).Should(Equal(0))
		Ω(M).Should(Equal(lim - 1))

		Ω(chisq(allBins)).Should(BeNumerically("<", 2.0))
		Ω(chisq(aBin)).Should(BeNumerically("<", 2.0))
		Ω(chisq(bBin)).Should(BeNumerically("<", 2.0))
		Ω(chisq(cBin)).Should(BeNumerically("<", 2.0))
		Ω(chisq(dBin)).Should(BeNumerically("<", 2.0))
	}, MustPassRepeatedly(20))

	It("validates the FastPerm algorithm", func() {
		p1 := make([]int, 100)
		p2 := make([]int, 100)
		rand.FastPerm(r, p1)
		rand.FastPerm(r, p2)
		Ω(p1).ShouldNot(Equal(p2))
		sort.Ints(p1)
		sort.Ints(p2)
		Ω(p1).Should(Equal(p2))
		expected := make([]int, 100)
		for i := 0; i < 100; i++ {
			expected[i] = i
		}
		Ω(p1).Should(Equal(expected))
	}, MustPassRepeatedly(20))

	It("validates PickSubsetWithoutReplacement", func() {
		subset1 := rand.PickSubsetWithoutReplacement(r, 10, 20)
		subset2 := rand.PickSubsetWithoutReplacement(r, 10, 20)
		Ω(subset1).ShouldNot(ConsistOf(subset2))
		for _, subset := range [][]int{subset1, subset2} {
			Ω(len(subset)).Should(Equal(10))
			counts := make([]int, 20)
			for _, s := range subset {
				counts[s]++
			}
			for _, c := range counts {
				Ω(c).Should(BeNumerically("<=", 1))
			}
		}
		// make sure we hit the bounds
		Eventually(rand.PickSubsetWithoutReplacement).WithArguments(r, 10, 20).Should(ContainElement(19))
		Eventually(rand.PickSubsetWithoutReplacement).WithArguments(r, 10, 20).Should(ContainElement(0))
	}, MustPassRepeatedly(20))
})
