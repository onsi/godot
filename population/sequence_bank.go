package population

import (
	"github.com/onsi/godot/sequence"
)

/*
The SequenceEntry contains a pointer to a single sequence (stored in the bank at BankIndex) along with a cache of information about the sequence.

Note that sequences never swap across regulatory regions - so which regulatory region a SequenceEntry is associated with remains fixed for its lifecycle.  However with diploids the entry may flip flop between being on the odd or even chromosome.

BindingSiteTargetIndex is the first index at whcih the regulatory region's binding site target is found in the sequence.  If it is -1 then the binding site target is not present in the sequence.

MatchingBitmask is a bitmask used to efficiently combine regulatory region matches and lookup fitness.  Read this next bit carefully to understand the conventions:

# For Haploids

If the regulatory region at index iRegion contains the binding site target (i.e. if BindingSiteTargetIndex >= 0) then we set the bitmask to:

MatchingBitmask = 1 << iRegion // i.e. we set the iRegion-th bit to 1

since the sequence entry is always associated with the same regulatory region we can make this assignment.  To calculate the haploid members total bit mask we simply OR together the bitmasks of the sequence entries.

# For Diploids

Diploids are a bit more complicated as the sequence entry may flip flop between being on the odd or even chromosome.  Note that the sequence entry is always associated with the same binding site target.  Members interleave their odd and even sequence entries as follows:

SequenceEntries = [even0, odd0, even1, odd1, ...]

let' further assume that iRegion indexes into **SequenceEntries**.  That means that the associated binding site target is at index iRegion/2 in the BindingSiteTargets slice.

If a SequenceEntry contains its BindingSiteTarget we always turn on and store the **odd** bitmask bit.  So:

MatchingBitmask = 1 << (iRegion - iRegion%2) //if iRegion is odd we lop off 1 index.

When combining the bitmasks for a diploid member we OR together the sequences as follows:

bitmask = (even0) | (odd0 << 1) | (even1) | (odd1 << 1) | ...

you'll see this fiddly logic throughout the diploid code.  Lastly by convention even chromosomes are from the mom and odd chromosomes are from the dad.
*/

type SequenceEntry struct {
	Sequence               sequence.Sequence
	BindingSiteTargetIndex int
	BankIndex              int
	MatchingBitmask        uint64
}

func NewSequenceEntry(sequenceLength int, bankIndex int) *SequenceEntry {
	return &SequenceEntry{
		Sequence:               make(sequence.Sequence, sequenceLength),
		BindingSiteTargetIndex: -1,
		BankIndex:              bankIndex,
		MatchingBitmask:        0,
	}
}

/*
Godot's copy-on-write approach to mutation incurs overhead in the form of malloc calls for every mutation.

The SequenceBank is a pool of pre-allocated sequences that can be used instead of allocating new memory for each mutation.  The first iteration of the SequenceBank took a reference-counting approach but this proved too expensive during the delta-correction of the Progeny Phase.  The current approach simply performs a single (relatively expensive, but amortized over many mutations) pass to free any sequences that are no longer in use.

Since the knowledge of which sequences are in use lives in the population of members, SequenceBanks is not particularly useful on its own.  In particular, note the implementation of reclaimSequenceBankSpace() which reuses the SequenceBank's InUse map to track which sequences are in use.
*/

type SequenceBank struct {
	entries      []*SequenceEntry
	available    []int
	numAvailable int
	inUse        map[int]bool
}

func NewSequenceBank(size int, sequenceLength int) *SequenceBank {
	sb := &SequenceBank{
		entries:      make([]*SequenceEntry, size),
		available:    make([]int, size),
		inUse:        make(map[int]bool, size),
		numAvailable: size,
	}

	for i := 0; i < size; i++ {
		sb.entries[i] = NewSequenceEntry(sequenceLength, i)
		sb.available[i] = i
	}

	return sb
}

func (sb *SequenceBank) Next() *SequenceEntry {
	if sb.numAvailable == 0 {
		return nil
	}

	sb.numAvailable--
	return sb.entries[sb.available[sb.numAvailable]]
}

func (sb *SequenceBank) NextAndReclaimIfNecessary(inUseMembers ...Members) *SequenceEntry {
	result := sb.Next()
	if result == nil {
		sb.ReclaimSequenceBankSpace(inUseMembers...)
		result = sb.Next()
		if result == nil {
			panic("out of sequence bank space")
		}
	}
	return result
}

func (sb *SequenceBank) Free(sequenceEntry *SequenceEntry) {
	sb.available[sb.numAvailable] = sequenceEntry.BankIndex
	sb.numAvailable++
}

func (sb *SequenceBank) ReclaimSequenceBankSpace(inUseMembers ...Members) {
	numRegions := len(inUseMembers[0][0].SequenceEntries)
	var i, j int
	for _, members := range inUseMembers {
		numMembers := len(members)
		for i = 0; i < numMembers; i++ {
			for j = 0; j < numRegions; j++ {
				sb.inUse[members[i].SequenceEntries[j].BankIndex] = true
			}
		}
	}
	sb.numAvailable = 0
	lenAvailable := len(sb.available)
	for i = 0; i < lenAvailable; i++ {
		if sb.inUse[i] {
			sb.inUse[i] = false
		} else {
			sb.available[sb.numAvailable] = i
			sb.numAvailable++
		}
	}
}

type PersistedSequenceBank struct {
	Entries        []*SequenceEntry
	SequenceLength int
}

func (sb *SequenceBank) Persist() *PersistedSequenceBank {
	p := &PersistedSequenceBank{
		Entries:        make([]*SequenceEntry, len(sb.entries)),
		SequenceLength: len(sb.entries[0].Sequence),
	}
	for i := 0; i < len(sb.entries); i++ {
		sb.inUse[i] = true
	}
	for i := 0; i < sb.numAvailable; i++ {
		sb.inUse[sb.available[i]] = false
	}
	for i := 0; i < len(sb.entries); i++ {
		if sb.inUse[i] {
			p.Entries[i] = sb.entries[i]
			sb.inUse[i] = false
		}
	}
	return p
}

func FromPersistedSequenceBank(p *PersistedSequenceBank) *SequenceBank {
	sb := NewSequenceBank(len(p.Entries), p.SequenceLength)
	sb.numAvailable = 0
	sb.available = make([]int, len(p.Entries))
	for i, entry := range p.Entries {
		if entry != nil {
			sb.entries[i] = entry
		} else {
			sb.available[sb.numAvailable] = i
			sb.numAvailable++
		}
	}

	return sb
}
