package population

import (
	"github.com/onsi/godot/rand"
)

func (p *Population) NextMultinomialSamplingForHaploid() {
	// figure out how many children we need for each fitness bin
	targetCounts := rand.Multinomial(p.r, p.PopulationSize, p.FitnessBins.NormalizedWeights())

	// now we populate the children by randomly picking the target counts form the relevant fitness bin regions in the parents
	p.FitnessBins, p.NumWinners = p.Scratch.AttainTargetCountsViaSampling(p.r, p.Members, p.FitnessBins, targetCounts, p.NumWinners)

	// we have our new generation, let's apply any mutations
	// note that mutate does the FitnessBins bookkeeping for us
	p.FitnessBins, p.NumWinners = p.Mutate(p.MutationsThisRound(), p.Scratch, p.FitnessBins, p.NumWinners)

	p.Members, p.Scratch = p.Scratch, p.Members
}

func (p *Population) NextMultinomialDeltaForHaploid() {
	if len(p.FitnessBins) > 1 {
		// we only need to bother reproducing if we have more than 1 bin
		// figure out how many children we need for each fitness bin
		targetCounts := rand.Multinomial(p.r, p.PopulationSize, p.FitnessBins.NormalizedWeights())
		// and get there by minimally shuffling members around
		p.FitnessBins, p.NumWinners = p.Members.AttainTargetCountsViaDeltaShuffling(p.r, p.FitnessBins, targetCounts, p.NumWinners)
	}

	if p.GenerationsToApplyDeltaCorrection != 0 && p.Generation%p.GenerationsToApplyDeltaCorrection == 0 {
		p.NumWinners = p.Members.ApplyHighlanderDeltaCorrection(p.r, p.FitnessBins)
	}

	// phew! we have our new generation, let's apply any mutations
	// note that mutate does the FitnessBins bookkeeping for us
	p.FitnessBins, p.NumWinners = p.Mutate(p.MutationsThisRound(), p.Members, p.FitnessBins, p.NumWinners)

}
func (p *Population) NextMultinomialDeltaStochasticForHaploid() {
	if len(p.FitnessBins) > 1 {
		// we only need to bother reproducing if we have more than 1 bin
		// figure out how many children we need for each fitness bin
		targetCounts := rand.Multinomial(p.r, p.PopulationSize, p.FitnessBins.NormalizedWeights())
		// and get there by minimally shuffling members around
		p.FitnessBins, p.NumWinners = p.Members.AttainTargetCountsViaDeltaShuffling(p.r, p.FitnessBins, targetCounts, p.NumWinners)
	}

	for i := range p.FitnessBins {
		fb := p.FitnessBins[i]
		if fb.Count < 2 {
			continue // no need to compute a ∆T for bins of size < 2
		}
		if fb.SD_LastFixedGeneration == 0 {
			// first time we've seen this bin - we need to initialize its ∆T bookkeeping
			fb.SD_LastFixedGeneration = p.Generation
			fb.SD_StochasticDeltaT = GenerateStochasticDeltaT(p.r, p.l1paCache, fb.Count)
			fb.SD_CountWhenStochasticDeltaTComputed = fb.Count
			continue
		}
		// has our count changed substantially since we last computed a ∆T?
		dc := (fb.Count - fb.SD_CountWhenStochasticDeltaTComputed)
		if dc < 0 {
			dc = -dc
		}
		if dc*10 > fb.SD_CountWhenStochasticDeltaTComputed {
			fb.SD_StochasticDeltaT = GenerateStochasticDeltaT(p.r, p.l1paCache, fb.Count)
			fb.SD_CountWhenStochasticDeltaTComputed = fb.Count
		}
		if p.Generation >= fb.SD_LastFixedGeneration+fb.SD_StochasticDeltaT {
			p.NumWinners = p.Members.ApplyHighlanderDeltaCorrectionToFitnessBin(p.r, fb, p.NumWinners)
			fb.SD_LastFixedGeneration = p.Generation
			fb.SD_StochasticDeltaT = GenerateStochasticDeltaT(p.r, p.l1paCache, fb.Count)
			fb.SD_CountWhenStochasticDeltaTComputed = fb.Count
		}
	}

	// phew! we have our new generation, let's apply any mutations
	// note that mutate does the FitnessBins bookkeeping for us
	p.FitnessBins, p.NumWinners = p.Mutate(p.MutationsThisRound(), p.Members, p.FitnessBins, p.NumWinners)
}
