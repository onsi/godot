package population

import (
	"github.com/onsi/godot/rand"
	"github.com/onsi/godot/sequence"
)

func (p *Population) NextMultinomialSamplingForDiploid() {
	var numWinners int

	popSize := p.PopulationSize
	// figure out how many parents we need from each fitness bin
	targetCounts := rand.Multinomial(p.r, popSize*2, p.FitnessBins.NormalizedWeights())

	// generate the parents by randomly picking the target counts form the relevant fitness bin regions
	p.DiploidParents.AttainTargetCountsViaSamplingWithoutComputingWinningCount(p.r, p.Members, p.FitnessBins, targetCounts)

	// shuffle the parents
	p.DiploidParents.Shuffle(p.r)

	var mom, dad, child, parent *Member
	r64, i64 := p.r.Uint64(), 64

	nTotReg := p.NumRegulatoryRegions * 2
	var i, j, fi int

	fbs := make(FitnessBins, 0, 10)
	parents := p.DiploidParents

	var seq1, seq2 *SequenceEntry
	var matchingSequenceEntriesBitmask uint64
	fitnessLookup := p.FitnessLookup
	var fitnessAndWinner *FitnessAndWinner
	var fitness float64

	// generate the children by combining shuffled parents
	for i = 0; i < popSize; i++ {
		mom, dad = parents[2*i], parents[2*i+1]

		child = p.Scratch[i] // we'll be reusing the scratch space and overwriting it
		matchingSequenceEntriesBitmask = 0

		for j = 0; j < nTotReg; j += 2 {
			if i64 == 0 {
				//reset our random bit counter
				r64, i64 = p.r.Uint64(), 64
			}

			//decide if we're grabbing our maternal grandma's info or our maternal grandpa's info
			seq1 = mom.SequenceEntries[j+int(r64&1)]
			r64 >>= 1
			seq2 = dad.SequenceEntries[j+int(r64&1)]
			r64 >>= 1
			i64 -= 2

			matchingSequenceEntriesBitmask |= seq1.MatchingBitmask | (seq2.MatchingBitmask << 1)
			child.SequenceEntries[j] = seq1
			child.SequenceEntries[j+1] = seq2
		}
		child.MatchingSequenceEntriesBitmask = matchingSequenceEntriesBitmask
		fitnessAndWinner = fitnessLookup[matchingSequenceEntriesBitmask]
		fitness, child.Fitness, child.Winner = fitnessAndWinner.Fitness, fitnessAndWinner.Fitness, fitnessAndWinner.Winner

		if fitnessAndWinner.Winner {
			numWinners++
		}

		for fi = 0; fi < len(fbs); fi++ {
			if fbs[fi].Fitness == fitness {
				fbs[fi].Count++
				break
			}
		}
		if fi == len(fbs) {
			fbs = append(fbs, &FitnessBin{Fitness: fitness, Count: 1})
		}
	}

	// apply recombinations - TODO, does not handle double-crossovers which are rare but do exist
	recombinations := p.RecombinationsThisRound()
	for i = 0; i < len(recombinations); i++ {
		iMember, iRegion, iNuc := p.IndicesForMutationLocation(recombinations[i])
		child = p.Scratch[iMember]
		oldFitness, oldWinner := child.Fitness, child.Winner

		recombinedSeqEnt := p.sequenceBank.NextAndReclaimIfNecessary(p.Scratch, parents)
		parent = parents[2*iMember+iRegion%2]

		didRecombine := child.RecombineDiploid(p.PopulationParameters, p.FitnessLookup, recombinedSeqEnt, p.r, iRegion, iNuc, p.BindingSiteTargets[iRegion/2], parent.SequenceEntries[iRegion-iRegion%2], parent.SequenceEntries[iRegion-iRegion%2+1])

		if !didRecombine {
			p.sequenceBank.Free(recombinedSeqEnt)
			continue
		}

		p.NumCumulativeRecombinations++
		if oldWinner && !child.Winner {
			numWinners--
		} else if !oldWinner && child.Winner {
			numWinners++
		}
		if child.Fitness != oldFitness {
			for fi = 0; fi < len(fbs); fi++ {
				if fbs[fi].Fitness == oldFitness {
					fbs[fi].Count--
					break
				}
			}
			for fi = 0; fi < len(fbs); fi++ {
				if fbs[fi].Fitness == child.Fitness {
					fbs[fi].Count++
					break
				}
			}
			if fi == len(fbs) {
				fbs = append(fbs, &FitnessBin{Fitness: child.Fitness, Count: 1})
			}
		}
	}

	// tidy up the fitness bins
	fbs = FitnessBinsFromFitnessCounts(fbs)
	var fb *FitnessBin

	for i = 0; i < popSize; i++ {
		child = p.Scratch[i]
		for fi = 0; fi < len(fbs); fi++ {
			fb = fbs[fi]
			if child.Fitness == fb.Fitness {
				p.Members[fb.Index], p.Scratch[i] = child, p.Members[fb.Index]
				fb.Index++
				break
			}
		}
	}
	i = 0
	for fi = 0; fi < len(fbs); fi++ {
		fbs[fi].Index = i
		i += fbs[fi].Count
	}
	p.FitnessBins = fbs

	p.FitnessBins, p.NumWinners = p.Mutate(p.MutationsThisRound(), p.Members, p.FitnessBins, numWinners)
}

func (p *Population) NextMultinomialDeltaForDiploid() {
	didMutate := false
	if len(p.FitnessBins) > 1 || p.Generation%100 == 0 {
		//propagate fitness the hard way
		//also, periodically shuffle the chromosomes around
		p.NextMultinomialSamplingForDiploid()
		didMutate = true
	}

	if p.GenerationsToApplyDeltaCorrection != 0 && p.Generation%p.GenerationsToApplyDeltaCorrection == 0 {
		//apply the delta correction
		p.NumWinners = p.Members.ApplyHighlanderDiploidDeltaCorrection(p.r, p.FitnessBins)
	}

	//now apply the mutations
	if !didMutate {
		recombinations := p.RecombinationsThisRound()
		idxForMutationsWithChangedFitness := make([]int, 0, len(recombinations))
		for i := 0; i < len(recombinations); i++ {
			iMember, iRegion, iNuc := p.IndicesForMutationLocation(recombinations[i])
			child := p.Members[iMember].Clone()
			oldFitness, oldWinner := child.Fitness, child.Winner
			recombinedSeqEnt := p.sequenceBank.NextAndReclaimIfNecessary(p.Members)
			didRecombine := child.RecombineDiploid(p.PopulationParameters, p.FitnessLookup, recombinedSeqEnt, p.r, iRegion, iNuc, p.BindingSiteTargets[iRegion/2], child.SequenceEntries[iRegion-iRegion%2], child.SequenceEntries[iRegion-iRegion%2+1])
			if !didRecombine {
				p.sequenceBank.Free(recombinedSeqEnt)
				continue
			}

			p.NumCumulativeRecombinations++
			if child.Fitness != oldFitness {
				idxForMutationsWithChangedFitness = append(idxForMutationsWithChangedFitness, iMember)
			}
			if oldWinner && !child.Winner {
				p.NumWinners--
			} else if !oldWinner && child.Winner {
				p.NumWinners++
			}
			p.Members[iMember] = child
		}
		SortAndDedupe(idxForMutationsWithChangedFitness)
		p.FitnessBins = p.Members.TidyUpMutants(idxForMutationsWithChangedFitness, p.FitnessBins)
		p.FitnessBins, p.NumWinners = p.Mutate(p.MutationsThisRound(), p.Members, p.FitnessBins, p.NumWinners)
	}
}

func (m *Member) RecombineDiploid(p PopulationParameters, fitnessLookup []*FitnessAndWinner, recombinedSeqEnt *SequenceEntry, r rand.Rand, iRegion int, iNuc int, bindingSiteTarget sequence.Sequence, parentSeqA *SequenceEntry, parentSeqB *SequenceEntry) bool {
	var seq1, seq2 *SequenceEntry

	seq1 = m.SequenceEntries[iRegion]
	if parentSeqA.BankIndex != seq1.BankIndex {
		seq2 = parentSeqA
	} else if parentSeqB.BankIndex != seq1.BankIndex {
		seq2 = parentSeqB
	} else {
		seq2 = parentSeqA // it doesn't matter which one we pick, they are the same and both match the child
		if p.DiploidRecombinationStochasticity == DiploidRecombinationStochasticityNone {
			// for precise recombination this case is trivial and we can just return
			return false
		}
	}

	seqLen := p.RegulatoryRegionSize
	var seq1Start, seq1End, seq2Start, seq2End int

	switch p.DiploidRecombinationStochasticity {
	case DiploidRecombinationStochasticityNone:
		seq1Start = 0
		seq2Start = iNuc
	case DiploidRecombinationStochasticityFull:
		seq1Start = r.Intn(seqLen - iNuc)
		if iNuc == 0 {
			seq2Start = 0
		} else {
			seq2Start = r.Intn(iNuc)
		}
	case DiploidRecombinationStochasticityAnchored:
		seq1Start = r.Intn(seqLen - iNuc)
		seq2Start = iNuc
	}
	seq1End = seq1Start + iNuc
	seq2End = seq2Start + (seqLen - iNuc)

	copy(recombinedSeqEnt.Sequence, seq1.Sequence[seq1Start:seq1End])
	copy(recombinedSeqEnt.Sequence[iNuc:], seq2.Sequence[seq2Start:seq2End])
	recombinedSeqEnt.BindingSiteTargetIndex = -1
	recombinedSeqEnt.MatchingBitmask = 0

	if seq1.BindingSiteTargetIndex >= 0 && seq1.BindingSiteTargetIndex >= seq1Start && seq1.BindingSiteTargetIndex+len(bindingSiteTarget) <= seq1End {
		//seq1 had it and we haven't messed with it
		recombinedSeqEnt.BindingSiteTargetIndex = seq1.BindingSiteTargetIndex - seq1Start
	}
	if recombinedSeqEnt.BindingSiteTargetIndex < 0 && seq2.BindingSiteTargetIndex >= seq2Start && seq2.BindingSiteTargetIndex+len(bindingSiteTarget) <= seq2End {
		//seq2 had it and we haven't messed with it
		recombinedSeqEnt.BindingSiteTargetIndex = seq2.BindingSiteTargetIndex - seq2Start + iNuc
	}
	if recombinedSeqEnt.BindingSiteTargetIndex < 0 {
		// let's see if the combination of seq1 and seq2 created a binding site
		recombinedSeqEnt.BindingSiteTargetIndex = recombinedSeqEnt.Sequence.SubsequenceIndex(bindingSiteTarget)
	}
	if recombinedSeqEnt.BindingSiteTargetIndex >= 0 {
		recombinedSeqEnt.MatchingBitmask = 1 << uint(iRegion-iRegion%2)
	}

	m.SequenceEntries[iRegion] = recombinedSeqEnt
	m.MatchingSequenceEntriesBitmask = m.MatchingSequenceEntriesBitmask&(^(1 << uint(iRegion))) | (recombinedSeqEnt.MatchingBitmask << (iRegion % 2))
	fitnessAndWinner := fitnessLookup[m.MatchingSequenceEntriesBitmask]
	m.Fitness, m.Winner = fitnessAndWinner.Fitness, fitnessAndWinner.Winner
	return true
}
