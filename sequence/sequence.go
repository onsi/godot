package sequence

import (
	"strings"

	"github.com/onsi/godot/rand"
)

type Nucleotide uint8

const (
	A Nucleotide = iota
	C
	G
	T
)

func (n Nucleotide) String() string {
	switch n {
	case A:
		return "A"
	case C:
		return "C"
	case G:
		return "G"
	case T:
		return "T"
	}
	return "😳"
}

type Sequence []Nucleotide

func GenerateRandomSequence(r rand.Rand, size int) Sequence {
	out := make(Sequence, size)
	for i := 0; i < size; i++ {
		out[i] = Nucleotide(r.Intn(4))
	}
	return out
}

func (s Sequence) Clone() Sequence {
	out := make(Sequence, len(s))
	copy(out, s)
	return out
}

func (s Sequence) String() string {
	out := &strings.Builder{}
	for i, n := range s {
		out.WriteString(n.String())
		if i%80 == 79 && i < len(s)-1 {
			out.WriteString("\n")
		}
	}
	return out.String()
}

func (s Sequence) GomegaString() string {
	return s.String()
	out := &strings.Builder{}
	for i, n := range s {
		out.WriteString(n.String())
		if i%80 == 79 && i < len(s)-1 {
			out.WriteString("\n")
		}
	}
	return out.String()
}

func (s Sequence) Diff(o Sequence) string {
	out := &strings.Builder{}
	for i := range s {
		if s[i] == o[i] {
			out.WriteString("-")
		} else {
			out.WriteString(o[i].String())
		}
	}
	return out.String()
}

func (s Sequence) CloneAndMutate(clone Sequence, r rand.Rand, iNucleotide int) Sequence {
	copy(clone, s)
	clone[iNucleotide] = (clone[iNucleotide] + Nucleotide(1+rand.OneInt(r, 3))) % 4
	return clone
}

func (s Sequence) SubsequenceIndex(sub Sequence) int {
	subI := 0
	if len(sub) == 0 {
		return 0
	}
	for i := 0; i < len(s); i++ {
		if s[i] == sub[subI] {
			subI++
			if subI == len(sub) {
				return i - len(sub) + 1
			}
		} else {
			if subI > 0 {
				i -= subI
			}
			subI = 0
		}
	}
	return -1

}

func (s Sequence) ContainsSubsequence(sub Sequence) bool {
	return s.SubsequenceIndex(sub) >= 0
}

func (s Sequence) SubsequenceIndexAroundIndex(iNucleotide int, sub Sequence) int {
	lenSub := len(sub)
	subI := 0
	if lenSub == 0 {
		return 0
	}
	startI := iNucleotide - lenSub - 1
	if startI < 0 {
		startI = 0
	}
	stopI := iNucleotide + lenSub + 1
	if stopI > len(s) {
		stopI = len(s)
	}
	for i := startI; i < stopI; i++ {
		if s[i] == sub[subI] {
			subI++
			if subI == lenSub {
				return i - lenSub + 1
			}
		} else {
			i -= subI
			subI = 0
		}
	}
	return -1

}

func (s Sequence) ContainsSubsequenceAroundIndex(iNucleotide int, sub Sequence) bool {
	return s.SubsequenceIndexAroundIndex(iNucleotide, sub) >= 0
}

func (s Sequence) ContainsSubsequenceDN(sub Sequence, n int) bool {
	var subI int
	numSkipped := 0
	if len(sub) == 0 {
		return true
	}
	for i := 0; i <= len(s)-len(sub); i++ {
		numSkipped = 0
		for subI = 0; subI < len(sub); subI++ {
			if s[i+subI] != sub[subI] {
				if numSkipped < n {
					numSkipped += 1
				} else {
					break
				}
			}
			if subI == len(sub)-1 {
				return true
			}
		}
	}
	return false
}
