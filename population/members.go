package population

import (
	"math/bits"

	"github.com/onsi/godot/rand"
	"github.com/onsi/godot/sequence"
)

type Member struct {
	SequenceEntries                []*SequenceEntry
	Fitness                        float64
	MatchingSequenceEntriesBitmask uint64
	Winner                         bool
}

func (m *Member) Clone() *Member {
	clonedSequenceEntries := make([]*SequenceEntry, len(m.SequenceEntries))
	copy(clonedSequenceEntries, m.SequenceEntries)
	return &Member{
		SequenceEntries:                clonedSequenceEntries,
		Fitness:                        m.Fitness,
		MatchingSequenceEntriesBitmask: m.MatchingSequenceEntriesBitmask,
		Winner:                         m.Winner,
	}
}

func (m *Member) CloneAndMutate(p PopulationParameters, fitnessLookup []*FitnessAndWinner, mutatedSequenceEntry *SequenceEntry, r rand.Rand, iRegion int, iNucleotide int, bindingSiteTarget sequence.Sequence) (*Member, bool) {
	clonedSequenceEntries := make([]*SequenceEntry, len(m.SequenceEntries))
	copy(clonedSequenceEntries, m.SequenceEntries)
	clonedSequenceEntries[iRegion] = mutatedSequenceEntry

	originalSequenceEntry := m.SequenceEntries[iRegion]

	//copy and mutate the sequence
	copy(mutatedSequenceEntry.Sequence, originalSequenceEntry.Sequence)
	mutatedSequenceEntry.Sequence[iNucleotide] = (mutatedSequenceEntry.Sequence[iNucleotide] + sequence.Nucleotide(1+rand.OneInt(r, 3))) % 4
	mutatedSequenceEntry.BindingSiteTargetIndex = -1
	mutatedSequenceEntry.MatchingBitmask = 0

	isBackMutation := false
	if originalSequenceEntry.BindingSiteTargetIndex < 0 {
		// we did not have a binding site in this regulatory region so let's see if we gained it
		mutatedSequenceEntry.BindingSiteTargetIndex = mutatedSequenceEntry.Sequence.SubsequenceIndexAroundIndex(iNucleotide, bindingSiteTarget)
	} else {
		// we already had a binding site so let's see if we lost it
		delta := (iNucleotide - originalSequenceEntry.BindingSiteTargetIndex)
		if delta >= 0 && delta < len(bindingSiteTarget) {
			// we may have lost the binding site - but there could be another one somewhere.  check the whole sequence
			mutatedSequenceEntry.BindingSiteTargetIndex = mutatedSequenceEntry.Sequence.SubsequenceIndex(bindingSiteTarget)
			isBackMutation = mutatedSequenceEntry.BindingSiteTargetIndex < 0
		} else {
			// we didn't lose it - keep what we had
			mutatedSequenceEntry.BindingSiteTargetIndex = originalSequenceEntry.BindingSiteTargetIndex
		}
	}

	// TODO support disallowBackMutation for diploid
	// we'll have to take recessive vs dominant into account, etc.
	if isBackMutation && p.DisallowBackMutations && !p.DiploidPopulation {
		regionIsSilent := false
		if p.RequireFixedOrder {
			for i := 0; i < iRegion; i++ {
				if clonedSequenceEntries[i].BindingSiteTargetIndex < 0 {
					//a prior region hasn't been found yet so this region is silent
					regionIsSilent = true
					break
				}
			}
		}
		if !regionIsSilent {
			// we've lost a binding site, so we're going to reject this mutation
			return m, false
		}
	}
	out := &Member{
		SequenceEntries:                clonedSequenceEntries,
		MatchingSequenceEntriesBitmask: (m.MatchingSequenceEntriesBitmask & (^(1 << uint(iRegion)))),
	}
	if mutatedSequenceEntry.BindingSiteTargetIndex < 0 {
		mutatedSequenceEntry.MatchingBitmask = 0
	} else {
		if p.DiploidPopulation {
			mutatedSequenceEntry.MatchingBitmask = 1 << uint(iRegion-iRegion%2)
			out.MatchingSequenceEntriesBitmask |= mutatedSequenceEntry.MatchingBitmask << (iRegion % 2)
		} else {
			mutatedSequenceEntry.MatchingBitmask = 1 << uint(iRegion)
			out.MatchingSequenceEntriesBitmask |= mutatedSequenceEntry.MatchingBitmask
		}
	}
	out.Fitness = fitnessLookup[out.MatchingSequenceEntriesBitmask].Fitness
	out.Winner = fitnessLookup[out.MatchingSequenceEntriesBitmask].Winner
	return out, true
}

func (m *Member) RegulatoryRegions() []sequence.Sequence {
	regions := make([]sequence.Sequence, len(m.SequenceEntries))
	for i, seqEntry := range m.SequenceEntries {
		regions[i] = seqEntry.Sequence
	}
	return regions
}

type Members []*Member

func (pop Members) Shuffle(r rand.Rand) {
	//an inline random number generator taken from pgregory.net/rand
	randA := r.Uint64() //new seed every time
	randB := randA
	randC := randA
	randW := uint64(1)

	//inline all the variables to avoid stack allocations in the loop
	var randNum uint64
	var a, b, c, d int

	i := len(pop) - 1
	var i1, i2, i3 int
	for ; i > 4; i -= 4 {
		//an inline random number generator taken from pgregory.net/rand
		randNum = randA + randB + randW
		randW++
		randA, randB, randC = randB^(randB>>11), randC+(randC<<3), bits.RotateLeft64(randC, 24)+randNum

		i1, i2, i3 = i-1, i-2, i-3
		a = int(uint16((uint32(i+1) * uint32(uint16(randNum))) >> 16))
		b = int(uint16((uint32(i) * uint32(uint16(randNum>>16))) >> 16))
		c = int(uint16((uint32(i1) * uint32(uint16(randNum>>32))) >> 16))
		d = int(uint16((uint32(i2) * uint32(uint16(randNum>>48))) >> 16))

		pop[i], pop[a] = pop[a], pop[i]
		pop[i1], pop[b] = pop[b], pop[i1]
		pop[i2], pop[c] = pop[c], pop[i2]
		pop[i3], pop[d] = pop[d], pop[i3]
	}
	for ; i >= 1; i-- {
		j := rand.OneInt(r, uint16(i+1))
		pop[i], pop[j] = pop[j], pop[i]
	}
}

func (pop Members) AttainTargetCountsViaSampling(r rand.Rand, parents Members, fb FitnessBins, targetCounts []int, initialNumWinners int) (FitnessBins, int) {
	numWinners := 0
	// counting winners is expensive, so we only do it if we have to
	if initialNumWinners > 0 {
		//an inline random number generator taken from pgregory.net/rand
		randA := r.Uint64() //new seed every time
		randB := randA
		randC := randA
		randW := uint64(1)

		//inline all the variables to avoid stack allocations in the loop
		var randNum uint64
		var a, b, c, d int
		var n uint32
		var j, fbIdx int

		// and now generate the children by randomly picking counts[i] from the parent area in region fb[i]
		idx := 0
		for i := 0; i < len(fb); i++ {
			if targetCounts[i] > 0 {
				n = uint32(fb[i].Count)
				j = 0
				fbIdx = fb[i].Index
				for ; j < targetCounts[i]-3; j += 4 {
					//an inline random number generator taken from pgregory.net/rand
					randNum = randA + randB + randW
					randW++
					randA, randB, randC = randB^(randB>>11), randC+(randC<<3), bits.RotateLeft64(randC, 24)+randNum

					a = fbIdx + int(uint16(((n)*uint32(uint16(randNum)))>>16))
					b = fbIdx + int(uint16(((n)*uint32(uint16(randNum>>16)))>>16))
					c = fbIdx + int(uint16(((n)*uint32(uint16(randNum>>32)))>>16))
					d = fbIdx + int(uint16(((n)*uint32(uint16(randNum>>48)))>>16))

					pop[idx] = parents[a]
					if parents[a].Winner {
						numWinners++
					}
					pop[idx+1] = parents[b]
					if parents[b].Winner {
						numWinners++
					}
					pop[idx+2] = parents[c]
					if parents[c].Winner {
						numWinners++
					}
					pop[idx+3] = parents[d]
					if parents[d].Winner {
						numWinners++
					}
					idx += 4
				}
				for ; j < targetCounts[i]; j++ {
					a := fbIdx + rand.OneInt(r, uint16(n))
					pop[idx] = parents[a]
					if parents[a].Winner {
						numWinners++
					}
					idx++
				}
			}
		}
	} else {
		pop.AttainTargetCountsViaSamplingWithoutComputingWinningCount(r, parents, fb, targetCounts)
	}

	// and generate the new fitness bins
	fb = fb.RedistributedCopyWithCounts(targetCounts)
	return fb, numWinners
}

func (pop Members) AttainTargetCountsViaSamplingWithoutComputingWinningCount(r rand.Rand, parents Members, fb FitnessBins, targetCounts []int) {
	//an inline random number generator taken from pgregory.net/rand
	randA := r.Uint64() //new seed every time
	randB := randA
	randC := randA
	randW := uint64(1)

	//inline all the variables to avoid stack allocations in the loop
	var randNum uint64
	var n uint32
	var j, fbIdx int

	// and now generate the children by randomly picking counts[i] from the parent area in region fb[i]
	idx := 0
	for i := 0; i < len(fb); i++ {
		if targetCounts[i] > 0 {
			n = uint32(fb[i].Count)
			j = 0
			fbIdx = fb[i].Index
			for ; j < targetCounts[i]-3; j += 4 {
				//an inline random number generator taken from pgregory.net/rand
				randNum = randA + randB + randW
				randW++
				randA, randB, randC = randB^(randB>>11), randC+(randC<<3), bits.RotateLeft64(randC, 24)+randNum

				pop[idx] = parents[fbIdx+int(uint16(((n)*uint32(uint16(randNum)))>>16))]
				pop[idx+1] = parents[fbIdx+int(uint16(((n)*uint32(uint16(randNum>>16)))>>16))]
				pop[idx+2] = parents[fbIdx+int(uint16(((n)*uint32(uint16(randNum>>32)))>>16))]
				pop[idx+3] = parents[fbIdx+int(uint16(((n)*uint32(uint16(randNum>>48)))>>16))]
				idx += 4
			}
			for ; j < targetCounts[i]; j++ {
				pop[idx] = parents[fbIdx+rand.OneInt(r, uint16(n))]
				idx++
			}
		}
	}
}

func (pop Members) AttainTargetCountsViaDeltaShuffling(r rand.Rand, fb FitnessBins, targetCounts []int, numWinners int) (FitnessBins, int) {
	// we'll pull out some helper variables to make the code more readable
	// the number of fitness buckets
	nfb := len(fb)
	// the current start index of each fitness bucket
	startIndices := make([]int, nfb)
	// the current number of members in each fitness bucket
	counts := make([]int, nfb)
	// the start index and counts for the subset of the fitness buckets that we can use to source new members from
	// we'll have to manage this carefully as we populate the next generation as we don't want to include
	// new members in the source as that could bias the statistics
	sourceIndices := make([]int, nfb)
	sourceCounts := make([]int, nfb)

	//our scratch pad for keeping track of how many members we're committing to add to each fitness bucket on this round
	commits := make([]int, nfb)
	for i := 0; i < nfb; i++ {
		startIndices[i] = fb[i].Index
		counts[i] = fb[i].Count
		sourceIndices[i] = fb[i].Index
		sourceCounts[i] = fb[i].Count
	}

	//we start on the left and work our way to the right - we only perform one overarching pass with multiple
	//sub-passes as we go
	for i := 0; i < nfb; i++ {
		//does the current bucket have any slots to give to others?
		available := counts[i] - targetCounts[i]

		if available <= 0 {
			//no, this bucket has no slots to give
			continue
		}
		if targetCounts[i] == 0 {
			//this bucket will go way so lets just deal with the numWinners book-keeping now
			jmax := startIndices[i] + counts[i]
			for j := startIndices[i]; j < jmax; j++ {
				if pop[j].Winner {
					numWinners--
				}
			}
		}
		//we have slots to give, so we'll start on the left and work our way back to this bucket
		committed := 0
		for j := 0; j < i; j++ {
			//does this bucket need any of our slots?
			needs := targetCounts[j] - counts[j]
			if needs > available {
				// this bucket has more needs that we can meet
				// let's give it all our available slots
				commits[j] = available
				committed += available
				available = 0
			} else if needs > 0 {
				// we can meet this bucket's needs let's give it as much as it needs
				commits[j] = needs
				committed += needs
				available -= needs
			} else {
				// this bucket doesn't need any of our slots
				commits[j] = 0

			}
		}
		//alright let's fulfill our commitments
		//we'll start by clearing out the left-most slots for the current bucket
		if committed > 0 {
			if targetCounts[i] > 0 { //if we're going away don't bother actually clearing the bucket, it'll just get overriden naturally
				numWinners -= pop.ClearLeftSlots(r, startIndices[i], counts[i], committed)
			}
			startIndices[i] += committed
			counts[i] -= committed
			sourceIndices[i] += committed
			sourceCounts[i] -= committed
		}

		//now we'll walk back to the left and fill in the slots we committed to
		cursor := startIndices[i]
		for j := i - 1; j >= 0; j-- {
			if commits[j] > 0 {
				cursor -= commits[j]
				committed -= commits[j]
				//we made commitments to this bucket, let's have it generate its new members
				numWinners += pop.GenerateNewMembersInSlots(r, sourceIndices[j], sourceCounts[j], cursor, commits[j])
			}
			if committed > 0 {
				//we have a gap remaining and this fitness bucket doesn't need to use any more of it
				//let's fill the gap (move the gap leftward, really) by moving this fitness bucket over to the right
				pop.MoveRight(r, startIndices[j], counts[j], committed)
			}
			startIndices[j] += committed
			sourceIndices[j] += committed //note that we do **not** modify the source counts, just the index
			counts[j] += commits[j]       //note that we update this down here only after we've moved the fitness bucket to the right
			cursor = startIndices[j]
		}

		//alright we're done with the left, now we work on the right
		committed = 0
		for j := i + 1; j < nfb; j++ {
			//does this bucket need any of our slots?
			needs := targetCounts[j] - counts[j]
			if needs > available {
				// this bucket has more needs that we can meet
				// let's give it all our available slots
				commits[j] = available
				committed += available
				available = 0
			} else if needs > 0 {
				// we can meet this bucket's needs let's give it as much as it needs
				commits[j] = needs
				committed += needs
				available -= needs
			} else {
				// this bucket doesn't need any of our slots
				commits[j] = 0
			}
		}

		//alright let's fulfill our commitments
		//this time we'll clear out our right-most slots
		if committed > 0 {
			if targetCounts[i] > 0 { //if we're going away don't bother actually clearing the bucket, it'll just get overriden naturally
				numWinners -= pop.ClearRightSlots(r, startIndices[i], counts[i], committed)
			}
			counts[i] -= committed
			sourceCounts[i] -= committed
		}

		//now we'll walk to the right and fill in the slots we committed to
		cursor = startIndices[i] + counts[i]
		for j := i + 1; j < nfb; j++ {
			if commits[j] > 0 {
				//we made commitments to this bucket, let's have it generate its new members
				numWinners += pop.GenerateNewMembersInSlots(r, sourceIndices[j], sourceCounts[j], cursor, commits[j])
				cursor += commits[j]
				committed -= commits[j]
			}
			if committed > 0 {
				//we have a gap reamining and this fitness bucket doesn't need to use any more of it
				//let's fill the gap (move the gap rightward, really) by moving this fitness bucket over to the left
				pop.MoveLeft(r, startIndices[j], counts[j], committed)
			}
			startIndices[j] -= (committed + commits[j])
			sourceIndices[j] -= committed //note that we do **not** modify the source counts
			counts[j] += commits[j]       //note that we update this down here only after we've moved the fitness bucket to the right
			cursor = startIndices[j] + counts[j]
		}
	}

	//now we need to update the fitness bookkeeping
	return fb.RedistributedCopyWithCounts(targetCounts), numWinners
}

// The highlander delta correction simply picks one member at random from each fitness bin and
// populates the whole bin.
func (pop Members) ApplyHighlanderDeltaCorrection(r rand.Rand, fb FitnessBins) int {
	// there can be only one... winner this generation
	numWinners := 0
	for i := 0; i < len(fb); i++ {
		srcIdx, srcCounts := fb[i].Index, fb[i].Count
		winner := pop[srcIdx+rand.OneInt(r, uint16(srcCounts))]
		if winner.Winner {
			numWinners += srcCounts
		}
		for j := 0; j < srcCounts; j++ {
			pop[srcIdx+j] = winner
		}
	}
	return numWinners
}

// The highlander delta correction is applied to a given fitness bin by multonimal-delta-stochastic
func (pop Members) ApplyHighlanderDeltaCorrectionToFitnessBin(r rand.Rand, fb *FitnessBin, originalWinners int) int {
	// there can be only one... winner this generation
	srcIdx, srcCounts := fb.Index, fb.Count
	winner := pop[srcIdx+rand.OneInt(r, uint16(srcCounts))]
	for j := 0; j < srcCounts; j++ {
		if pop[srcIdx+j].Winner {
			originalWinners--
		}
		pop[srcIdx+j] = winner
	}
	if winner.Winner {
		return originalWinners + srcCounts
	}
	return originalWinners
}

func (pop Members) ApplyHighlanderDiploidDeltaCorrection(r rand.Rand, fb FitnessBins) int {
	// there can be only one... winner this generation
	numWinners := 0
	for i := 0; i < len(fb); i++ {
		srcIdx, srcCounts := fb[i].Index, fb[i].Count
		winner := pop[srcIdx+rand.OneInt(r, uint16(srcCounts))]
		if winner.Winner {
			numWinners += srcCounts
		}
		for j := 0; j < srcCounts; j++ {
			copy(pop[srcIdx+j].SequenceEntries, winner.SequenceEntries)
			pop[srcIdx+j].MatchingSequenceEntriesBitmask = winner.MatchingSequenceEntriesBitmask
			pop[srcIdx+j].Fitness = winner.Fitness
			pop[srcIdx+j].Winner = winner.Winner
		}
	}
	return numWinners
}

// clear the n left-most slots in the segment pop[i:i+w]
// note that we don't actually nil these slots out, instead we randomly select a member
// to clear and then move it to the left
func (pop Members) ClearLeftSlots(r rand.Rand, i, w, nClear int) (numWinnersLost int) {
	if w == 0 || nClear == 0 {
		//nothing to do
		return 0
	}
	if w == nClear {
		//nothing to do, but we need to compute the correct number of winners lost
		for j := 0; j < nClear; j++ {
			if pop[i+j].Winner {
				numWinnersLost++
			}
		}
		return numWinnersLost
	}
	nKeep := w - nClear

	if nClear > nKeep {
		// we're clearing more than we're keeping, so focus on which elements to keep
		j := 0
		for ; j <= nKeep-4; j += 4 {
			a, b, c, d := rand.FourInts(r, uint16(w))
			pop[i+a], pop[i+w-j-1] = pop[i+w-j-1], pop[i+a]
			pop[i+b], pop[i+w-j-2] = pop[i+w-j-2], pop[i+b]
			pop[i+c], pop[i+w-j-3] = pop[i+w-j-3], pop[i+c]
			pop[i+d], pop[i+w-j-4] = pop[i+w-j-4], pop[i+d]
		}
		for ; j < nKeep; j++ {
			a := rand.OneInt(r, uint16(w))
			pop[i+a], pop[i+w-j-1] = pop[i+w-j-1], pop[i+a]
		}
	} else {
		// we're keeping more than we're clearing, so focus on which elements to clear
		j := 0
		for ; j <= nClear-4; j += 4 {
			a, b, c, d := rand.FourInts(r, uint16(w))
			pop[i+a], pop[i+j] = pop[i+j], pop[i+a]
			pop[i+b], pop[i+j+1] = pop[i+j+1], pop[i+b]
			pop[i+c], pop[i+j+2] = pop[i+j+2], pop[i+c]
			pop[i+d], pop[i+j+3] = pop[i+j+3], pop[i+d]
		}
		for ; j < nClear; j++ {
			a := rand.OneInt(r, uint16(w))
			pop[i+a], pop[i+j] = pop[i+j], pop[i+a]
		}
	}
	for j := 0; j < nClear; j++ {
		if pop[i+j].Winner {
			numWinnersLost++
		}
	}
	return numWinnersLost
}

// clear the n right-most slots in the segment pop[i:i+w]
// note that we don't actually nil these slots out, instead we randomly select a member
// to clear and then move it to the right
func (pop Members) ClearRightSlots(r rand.Rand, i, w, nClear int) (numWinnersLost int) {
	if w == 0 || nClear == 0 {
		//nothing to do
		return 0
	}
	if w == nClear {
		//nothing to do, but we need to compute the correct number of winners lost
		for j := 0; j < nClear; j++ {
			if pop[i+w-j-1].Winner {
				numWinnersLost++
			}
		}
		return numWinnersLost
	}
	nKeep := w - nClear
	if nClear > nKeep {
		// we're clearing more than we're keeping, so focus on which elements to keep
		j := 0
		for ; j <= nKeep-4; j += 4 {
			a, b, c, d := rand.FourInts(r, uint16(w))
			pop[i+a], pop[i+j] = pop[i+j], pop[i+a]
			pop[i+b], pop[i+j+1] = pop[i+j+1], pop[i+b]
			pop[i+c], pop[i+j+2] = pop[i+j+2], pop[i+c]
			pop[i+d], pop[i+j+3] = pop[i+j+3], pop[i+d]
		}
		for ; j < nKeep; j++ {
			a := rand.OneInt(r, uint16(w))
			pop[i+a], pop[i+j] = pop[i+j], pop[i+a]
		}
	} else {
		// we're keeping more than we're clearing, so focus on which elements to clear
		j := 0
		for ; j <= nClear-4; j += 4 {
			a, b, c, d := rand.FourInts(r, uint16(w))
			pop[i+a], pop[i+w-j-1] = pop[i+w-j-1], pop[i+a]
			pop[i+b], pop[i+w-j-2] = pop[i+w-j-2], pop[i+b]
			pop[i+c], pop[i+w-j-3] = pop[i+w-j-3], pop[i+c]
			pop[i+d], pop[i+w-j-4] = pop[i+w-j-4], pop[i+d]
		}
		for ; j < nClear; j++ {
			a := rand.OneInt(r, uint16(w))
			pop[i+a], pop[i+w-j-1] = pop[i+w-j-1], pop[i+a]
		}
	}
	for j := 0; j < nClear; j++ {
		if pop[i+w-j-1].Winner {
			numWinnersLost++
		}
	}
	return numWinnersLost
}

// move the segment pop[i:i+w] delta slots to the right
func (pop Members) MoveRight(r rand.Rand, i, w, delta int) {
	if delta == 0 || w == 0 {
		//nothing to do
		return
	}
	//figure out where we're putting elements
	target := i + w + delta - 1
	//and move them there
	for j := 0; j < delta && j < w; j++ {
		pop[target-j] = pop[i+j]
	}
}

// move the segment pop[i:i+w] delta slots to the left
func (pop Members) MoveLeft(r rand.Rand, i, w, delta int) {
	if delta == 0 || w == 0 {
		//nothing to do
		return
	}
	//figure out where we're putting elements
	target := i - delta
	//figure out where we're drawing from
	source := i + w - 1
	//and move them there
	for j := 0; j < delta && j < w; j++ {
		pop[target+j] = pop[source-j]
	}
}

// randomly select destw members from the sourcei:sourcei+sourcew segment and place them in the desti:desti+destw segment
func (pop Members) GenerateNewMembersInSlots(r rand.Rand, sourcei, sourcew, desti, destw int) (numWinnersGained int) {
	if destw == 0 {
		//nothing to do
		return 0
	}
	j := 0
	for ; j <= destw-4; j += 4 {
		a, b, c, d := rand.FourInts(r, uint16(sourcew))
		pop[desti+j] = pop[sourcei+a]
		if pop[sourcei+a].Winner {
			numWinnersGained++
		}
		pop[desti+j+1] = pop[sourcei+b]
		if pop[sourcei+b].Winner {
			numWinnersGained++
		}
		pop[desti+j+2] = pop[sourcei+c]
		if pop[sourcei+c].Winner {
			numWinnersGained++
		}
		pop[desti+j+3] = pop[sourcei+d]
		if pop[sourcei+d].Winner {
			numWinnersGained++
		}
	}
	for ; j < destw; j++ {
		a := rand.OneInt(r, uint16(sourcew))
		pop[desti+j] = pop[sourcei+a]
		if pop[sourcei+a].Winner {
			numWinnersGained++
		}
	}
	return numWinnersGained
}

// the children at mutantIdxs have mutated.
// we'll remove them and shunt everything to the left
// then we'll add them back in in the correct fitness bins
func (pop Members) TidyUpMutants(mutantIdxs []int, fb FitnessBins) FitnessBins {
	// first we'll pop out the mutants one at a time from right to left, shifting everything to the left as we go, note that we assume mutantIdxs is sorted
	mutants := make(Members, len(mutantIdxs))
	for i := len(mutantIdxs) - 1; i >= 0; i-- {
		mutants[i], fb = pop.RemoveMemberAndShiftLeft(mutantIdxs[i], fb)
	}
	// now we insert the mutants back in
	for _, mutant := range mutants {
		fb = pop.InsertMemberAndShiftRight(mutant, fb)
	}

	return fb
}

// remove the member at idx (and return it) and shift everything over to the left
func (pop Members) RemoveMemberAndShiftLeft(memberIdx int, fb FitnessBins) (*Member, FitnessBins) {
	member := pop[memberIdx]
	fbIdx := fb.IdxForMemberIdx(memberIdx)

	//pop the child out
	holeIdx := memberIdx

	if fb[fbIdx].Count > 1 {
		//if there are other members in this bin move the last one over to the hole
		pop[holeIdx] = pop[fb[fbIdx].Index+fb[fbIdx].Count-1]
		holeIdx = fb[fbIdx].Index + fb[fbIdx].Count - 1
		fb[fbIdx].Count--
		fbIdx++
	} else {
		//if we don't have any members left in this bin - drop it.
		fb = append(fb[:fbIdx], fb[fbIdx+1:]...)
	}

	//now we walk the bins to the right, filling the hole as we go...
	for ; fbIdx < len(fb); fbIdx++ {
		pop[holeIdx] = pop[fb[fbIdx].Index+fb[fbIdx].Count-1]
		holeIdx = fb[fbIdx].Index + fb[fbIdx].Count - 1
		fb[fbIdx].Index-- //...and keeping the bin bookkeeping in sync
	}
	return member, fb
}

// insert the provided member and shift everything over to the right
func (pop Members) InsertMemberAndShiftRight(member *Member, fb FitnessBins) FitnessBins {
	fbIdx, found := fb.InsertionIdxForFitness(member.Fitness)

	// first we move everything up to and including fbIdx one over to the right
	holeIdx := fb[len(fb)-1].Index + fb[len(fb)-1].Count

	for i := len(fb) - 1; i >= fbIdx; i-- {
		pop[holeIdx] = pop[fb[i].Index]
		holeIdx = fb[i].Index
		fb[i].Index++
	}
	pop[holeIdx] = member
	if found {
		//we actually want to add the member to the existing bin
		//since the hole is now to the left of the bin we simply increment the count and move the index
		fb[fbIdx].Index = holeIdx
		fb[fbIdx].Count++
	} else {
		//we have to insert a new bin to the left of fbIdx
		fb = append(fb[:fbIdx], append(FitnessBins{&FitnessBin{Fitness: member.Fitness, Count: 1, Index: holeIdx}}, fb[fbIdx:]...)...)
	}
	return fb
}
