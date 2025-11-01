package testhelpers

import (
	"fmt"

	"github.com/onsi/ginkgo/v2"

	"github.com/onsi/godot/sequence"
)

func N(nucleotide byte) sequence.Nucleotide {
	ginkgo.GinkgoHelper()
	switch nucleotide {
	case 'A':
		return sequence.A
	case 'C':
		return sequence.C
	case 'G':
		return sequence.G
	case 'T':
		return sequence.T
	default:
		ginkgo.Fail(fmt.Sprintf("Invalid nucleotide: %b", nucleotide))
	}
	return sequence.A
}

func S(nucleotides string) sequence.Sequence {
	out := make(sequence.Sequence, len(nucleotides))
	for i := range out {
		out[i] = N(nucleotides[i])
	}
	return out
}

func Ses(nucleotides ...string) []sequence.Sequence {
	out := make([]sequence.Sequence, len(nucleotides))
	for i := range out {
		out[i] = S(nucleotides[i])
	}
	return out
}
