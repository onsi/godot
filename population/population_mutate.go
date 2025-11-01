package population

import (
	"github.com/onsi/godot/rand"
	"github.com/onsi/godot/sequence"
)

func (p *Population) RecombinationsThisRound() []int {
	numMutations := rand.Binomial(p.r, p.GlobalGenomeSize, p.DiploidRecombinationRate)
	return rand.PickSubsetWithoutReplacement(p.r, numMutations, p.GlobalGenomeSize)
}

func (p *Population) MutationsThisRound() []int {
	numMutations := rand.Binomial(p.r, p.GlobalGenomeSize, p.MutationRate)
	return rand.PickSubsetWithoutReplacement(p.r, numMutations, p.GlobalGenomeSize)
}

func (p *Population) IndicesForMutationLocation(mutationLocation int) (memberIdx int, regionIdx int, nucleotideIdx int) {
	memberIdx = mutationLocation / p.MemberGenomeSize
	regionIdx = (mutationLocation % p.MemberGenomeSize) / p.RegulatoryRegionSize
	nucleotideIdx = mutationLocation % p.RegulatoryRegionSize
	return memberIdx, regionIdx, nucleotideIdx
}

func (p *Population) Mutate(mutationLocations []int, children Members, fb FitnessBins, numWinners int) (FitnessBins, int) {
	if len(mutationLocations) == 0 {
		return fb, numWinners
	}

	p.NumCumulativeMutations += len(mutationLocations)
	mutantIdxs := make([]int, len(mutationLocations))
	var didMutate bool
	isDiploid := p.IsDiploid()
	for i, mutationLocation := range mutationLocations {
		memberIdx, regionIdx, nucleotideIdx := p.IndicesForMutationLocation(mutationLocation)

		mutatedSequenceEntry := p.sequenceBank.NextAndReclaimIfNecessary(children)
		var bindingSiteTarget sequence.Sequence
		if isDiploid {
			bindingSiteTarget = p.BindingSiteTargets[regionIdx/2]
		} else {
			bindingSiteTarget = p.BindingSiteTargets[regionIdx]
		}

		wasWinner := children[memberIdx].Winner
		children[memberIdx], didMutate = children[memberIdx].CloneAndMutate(p.PopulationParameters, p.FitnessLookup, mutatedSequenceEntry, p.r, regionIdx, nucleotideIdx, bindingSiteTarget)

		if didMutate {
			if wasWinner && !children[memberIdx].Winner {
				numWinners--
			} else if !wasWinner && children[memberIdx].Winner {
				numWinners++
			}
		} else {
			p.NumCumulativeDisallowedMutations++
			p.NumCumulativeMutations--
			p.sequenceBank.Free(mutatedSequenceEntry)
		}

		mutantIdxs[i] = memberIdx
	}

	// now we dedupe mutantIdxs
	mutantIdxs = SortAndDedupe(mutantIdxs)

	// now for the hard part.  we need to move the mutants to the correct fitness bins
	// first we pare down to just the mutants that have changed fitness levels - these are the
	// only ones that need to be rebinned
	idxsForMutantsWithChangedFitness := make([]int, 0, len(mutantIdxs))
	for _, mutantIdx := range mutantIdxs {
		if fb.FitnessForMemberIdx(mutantIdx) != children[mutantIdx].Fitness {
			idxsForMutantsWithChangedFitness = append(idxsForMutantsWithChangedFitness, mutantIdx)
		}
	}
	//and now we tidy those mutants up
	fb = children.TidyUpMutants(idxsForMutantsWithChangedFitness, fb)
	return fb, numWinners
}
