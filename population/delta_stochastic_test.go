package population_test

import (
	"math"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/onsi/godot/population"
	"github.com/onsi/godot/rand"
)

var _ = Describe("DeltaStochastic", func() {
	It("can generate the L1PA Cache", func() {
		cache := population.ComputePACache(10_000)
		Ω(cache.PopulationSize).Should(Equal(10_000))
		Ω(len(cache.L1PA)).Should(Equal((10_000 - 1) * 10_000 / 2))

		//spot check:
		expected := math.Log((1 - 1/5.0) * (1 - 2/5.0) * (1 - 3/5.0))
		Ω(cache.L1PAFor(5, 4)).Should(Equal(expected))

		t := time.Now()
		population.ComputePACache(10_000)
		Ω(time.Since(t)).Should(BeNumerically("<", 1*time.Millisecond)) //should be cached now
	})

	It("can generate DTs", func() {
		cache := population.ComputePACache(10_000)
		r := rand.NewFastRand(uint64(GinkgoRandomSeed()))
		for i := 0; i < 1000; i++ {
			binSize := r.Intn(9_999) + 2
			dt := population.GenerateStochasticDeltaT(r, cache, binSize)
			// fmt.Println("binSize:", binSize, "∆T:", dt)
			Ω(dt).Should(BeNumerically(">", binSize/20)) // very unlikely to be less than 1/20th bin size
			Ω(dt).Should(BeNumerically("<", binSize*20)) //very unlikely to be more than 20x bin size
		}

		meandt := 0
		N := 10_000
		cache = population.ComputePACache(10_000)
		for i := 0; i < N; i++ {
			meandt += population.GenerateStochasticDeltaT(r, cache, 10_000)
		}
		meandt = meandt / N
		Ω(meandt).Should(BeNumerically("~", 29813, 500))
	})
})
