package population

import (
	"fmt"
	"slices"
)

type FitnessBin struct {
	Fitness float64
	Count   int
	Index   int

	SD_LastFixedGeneration               int // the last generation at which this bin was fixed
	SD_StochasticDeltaT                  int // the computed ∆T at which to next fix this bin
	SD_CountWhenStochasticDeltaTComputed int // the count at the time the ∆T was computed
}

func (fb *FitnessBin) Weight() float64 {
	return float64(fb.Count) * float64(fb.Fitness)
}

type FitnessBins []*FitnessBin

func (fb FitnessBins) Clone() FitnessBins {
	newFb := make(FitnessBins, len(fb))
	for i := 0; i < len(fb); i++ {
		newFb[i] = &FitnessBin{
			Fitness: fb[i].Fitness,
			Count:   fb[i].Count,
			Index:   fb[i].Index,

			SD_LastFixedGeneration:               fb[i].SD_LastFixedGeneration,
			SD_StochasticDeltaT:                  fb[i].SD_StochasticDeltaT,
			SD_CountWhenStochasticDeltaTComputed: fb[i].SD_CountWhenStochasticDeltaTComputed,
		}
	}
	return newFb
}

func (fb FitnessBins) NumNonempty() int {
	num := 0
	for i := 0; i < len(fb); i++ {
		if fb[i].Count > 0 {
			num++
		}
	}
	return num
}

func (fb FitnessBins) String() string {
	out := ""
	for i := 0; i < len(fb); i++ {
		out += fmt.Sprintf("%+v,", fb[i])
	}
	return out
}

func (fb FitnessBins) StatusString() string {
	out := ""
	for i := 0; i < len(fb); i++ {
		out += fmt.Sprintf("%.2f: {{bold}}%5d{{/}} ", fb[i].Fitness, fb[i].Count)
	}
	return out
}

func (fb FitnessBins) InsertionIdxForFitness(fitness float64) (int, bool) {
	for i := 0; i < len(fb); i++ {
		if fitness <= fb[i].Fitness {
			if fitness == fb[i].Fitness {
				return i, true
			} else {
				return i, false
			}
		}
	}
	return len(fb), false
}

func (fb FitnessBins) IdxForMemberIdx(idx int) int {
	for i := 0; i < len(fb); i++ {
		if idx < fb[i].Index+fb[i].Count {
			return i
		}
	}
	panic("idx out of bounds")
}

func (fb FitnessBins) FitnessForMemberIdx(idx int) float64 {
	return fb[fb.IdxForMemberIdx(idx)].Fitness
}

func (fb FitnessBins) NormalizedWeights() []float64 {
	out := make([]float64, len(fb))
	tot := 0.0
	for i := 0; i < len(fb); i++ {
		out[i] = fb[i].Weight()
		tot += out[i]
	}
	for i := 0; i < len(fb); i++ {
		out[i] /= tot
	}
	return out
}

func (fb FitnessBins) RedistributedCopyWithCounts(counts []int) FitnessBins {
	newFb := make(FitnessBins, 0, len(fb))
	idx := 0
	for i := 0; i < len(fb); i++ {
		if counts[i] > 0 {
			newFb = append(newFb, &FitnessBin{
				Fitness: fb[i].Fitness,
				Count:   counts[i],
				Index:   idx,

				SD_LastFixedGeneration:               fb[i].SD_LastFixedGeneration,
				SD_StochasticDeltaT:                  fb[i].SD_StochasticDeltaT,
				SD_CountWhenStochasticDeltaTComputed: fb[i].SD_CountWhenStochasticDeltaTComputed,
			})
			idx += counts[i]
		}
	}
	return newFb
}

func FitnessBinsFromFitnessCounts(fbs FitnessBins) FitnessBins {
	slices.SortFunc(fbs, func(a, b *FitnessBin) int {
		if a.Fitness < b.Fitness {
			return -1
		} else if a.Fitness > b.Fitness {
			return 1
		}
		return 0
	})

	idx := 0
	for i := 0; i < len(fbs); i++ {
		fbs[i].Index = idx
		idx += fbs[i].Count
	}
	return fbs
}
