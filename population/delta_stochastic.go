package population

import (
	"math"

	"github.com/onsi/godot/rand"
)

/*

DeltaT is the (stochastically sampled) fixation time for a population fitness bin.  It is drawn from a distribution that depends on the size of the bin.

Given a fitness bin size 2 <= N <= PopulationSize:

DeltaT = DeltaT_{N,N} + DeltaT_{N,N-1} + ... + DeltaT_{N,2}  (1)

Where DeltaT_{N,a} is drawn from a geometric distribution with p_{N,a} parameter given by:

p_{N,a} = 1 - Prod_{i=1}^{a-1} (1 - i/N) (2)

with 2 <= a <= N.

So, to compute DeltaT for a bin of size N we need to draw N-1 samples from geometric distributions with parameters p_{N,2}, p_{N,3}, ..., p_{N,N}.

To make this efficient, we precompute the p_{N,a} values for all N up to the population size, and store them in a flat PACache.

There are sum_{n=2}^N (n-1) = sum_{n=1}^{N-1} (n) = (N-1)*N/2 such values.

And we can index into the PACache for a given N and a using:

index(N,a) = (N-1)*(N-2)/2 + (a-2)  (3)
*/

type L1PACache struct {
	L1PA           []float64
	PopulationSize int
}

func (p *L1PACache) Idx(N, a int) int {
	return (N-1)*(N-2)/2 + (a - 2)
}

func (p *L1PACache) L1PAFor(N, a int) float64 {
	return p.L1PA[p.Idx(N, a)]
}

var cachedPA = map[int]*L1PACache{}

func ComputePACache(PopulationSize int) *L1PACache {
	if cache, found := cachedPA[PopulationSize]; found {
		return cache
	}
	num := (PopulationSize - 1) * PopulationSize / 2
	out := &L1PACache{
		L1PA:           make([]float64, num),
		PopulationSize: PopulationSize,
	}
	for n := 2; n <= PopulationSize; n++ {
		prod := 1.0
		for a := 2; a <= n; a++ {
			prod *= (1.0 - float64(a-1)/float64(n))
			// p = 1 - prod -- but we don't need it because, we:
			out.L1PA[out.Idx(n, a)] = math.Log(prod) // store log(1 - p) which is what rand.GeometricL1p wants
		}
	}
	cachedPA[PopulationSize] = out
	return out
}

var negInf = math.Inf(-1)

func GenerateStochasticDeltaT(r rand.Rand, l1paaCache *L1PACache, fitnessBinSize int) int {
	dt := 0
	idx := l1paaCache.Idx(fitnessBinSize, 2)
	for a := 2; a <= fitnessBinSize; a++ {
		l1pa := l1paaCache.L1PA[idx+a-2]
		if l1pa == negInf {
			dt += 1
			continue
		}
		dt += rand.GeometricL1p(r, l1pa)
	}
	return dt
}
