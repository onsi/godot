package population_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	"github.com/onsi/godot/population"
	"github.com/onsi/godot/sequence"
	. "github.com/onsi/gomega"
)

func TestPopulation(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Population Suite")
}

func SeqEnt(sequence sequence.Sequence, bindingSiteTargetIndex int, bankIndex int, matchingBitmask uint64) *population.SequenceEntry {
	return &population.SequenceEntry{
		Sequence:               sequence,
		BindingSiteTargetIndex: bindingSiteTargetIndex,
		BankIndex:              bankIndex,
		MatchingBitmask:        matchingBitmask,
	}
}

func UpdateSeqEnt(seqEnt *population.SequenceEntry, sequence sequence.Sequence, bindingSiteTarget sequence.Sequence, region int, isDiploidOption ...diploidTestBoolType) *population.SequenceEntry {
	isDiploid := false
	if len(isDiploidOption) == 1 {
		isDiploid = bool(isDiploidOption[0])
	}
	seqEnt.Sequence = sequence
	seqEnt.BindingSiteTargetIndex = sequence.SubsequenceIndex(bindingSiteTarget)
	if seqEnt.BindingSiteTargetIndex == -1 {
		seqEnt.MatchingBitmask = 0
	} else {
		if isDiploid {
			seqEnt.MatchingBitmask = 1 << uint(region-region%2)
		} else {
			seqEnt.MatchingBitmask = 1 << uint(region)
		}
	}
	return seqEnt
}

type diploidTestBoolType bool

const IsDiploid diploidTestBoolType = true

func M(args ...any) *population.Member {
	member := &population.Member{}
	isDiploid := false
	didSetBitmask := false
	var fitnessAndWinner []*population.FitnessAndWinner
	for _, arg := range args {
		switch a := arg.(type) {
		case *population.SequenceEntry:
			member.SequenceEntries = append(member.SequenceEntries, a)
		case float64:
			member.Fitness = a
		case uint64:
			member.MatchingSequenceEntriesBitmask = a
			didSetBitmask = true
		case bool:
			member.Winner = a
		case *population.FitnessAndWinner:
			member.Fitness = a.Fitness
			member.Winner = a.Winner
		case []*population.FitnessAndWinner:
			fitnessAndWinner = a
		case diploidTestBoolType:
			isDiploid = bool(a)
		}
	}

	if !didSetBitmask {
		matchingSequenceEntriesBitmask := uint64(0)
		if isDiploid {
			for i, seqEnt := range member.SequenceEntries {
				matchingSequenceEntriesBitmask |= seqEnt.MatchingBitmask << (i % 2)
			}
		} else {
			for _, seqEnt := range member.SequenceEntries {
				matchingSequenceEntriesBitmask |= seqEnt.MatchingBitmask
			}
		}

		member.MatchingSequenceEntriesBitmask = matchingSequenceEntriesBitmask
	}
	if fitnessAndWinner != nil {
		member.Fitness = fitnessAndWinner[member.MatchingSequenceEntriesBitmask].Fitness
		member.Winner = fitnessAndWinner[member.MatchingSequenceEntriesBitmask].Winner
	}
	return member
}
