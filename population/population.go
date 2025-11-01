package population

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"runtime"
	"strings"
	"time"

	"github.com/onsi/godot/rand"
	"github.com/onsi/godot/sequence"
	"github.com/onsi/say"
)

type Population struct {
	PopulationParameters
	PopulationRuntimeConfig
	Result

	Members Members
	Scratch Members
	// Diploid-specific book-keeping
	DiploidParents Members

	FitnessLookup []*FitnessAndWinner

	r            rand.Rand
	t            time.Time
	sequenceBank *SequenceBank
	l1paCache    *L1PACache
}

type PopulationStatus struct {
	PopulationParameters
	Result
}

// population fields that are exported and persisted in the database
type Result struct {
	Luca               []sequence.Sequence
	BindingSiteTargets []sequence.Sequence
	Generation         int
	FitnessBins        FitnessBins

	NumWinners                       int
	NumCumulativeMutations           int
	NumCumulativeDisallowedMutations int
	NumCumulativeRecombinations      int
	TimeElapsed                      time.Duration

	MemberGenomeSize int
	GlobalGenomeSize int

	FirstWinnerGeneration int
	WinningGeneration     int
}

func (r Result) Clone() Result {
	return Result{
		Luca:                             r.Luca,
		BindingSiteTargets:               r.BindingSiteTargets,
		Generation:                       r.Generation,
		FitnessBins:                      r.FitnessBins.Clone(),
		NumWinners:                       r.NumWinners,
		NumCumulativeMutations:           r.NumCumulativeMutations,
		NumCumulativeDisallowedMutations: r.NumCumulativeDisallowedMutations,
		NumCumulativeRecombinations:      r.NumCumulativeRecombinations,
		TimeElapsed:                      r.TimeElapsed,
		FirstWinnerGeneration:            r.FirstWinnerGeneration,
		WinningGeneration:                r.WinningGeneration,
	}
}

func NewPopulation(params PopulationParameters) *Population {
	p := &Population{
		PopulationParameters: params,
		FitnessLookup:        GenerateFitnessLookup(params),
		r:                    rand.NewFastRand(params.Seed),
		sequenceBank:         NewSequenceBank(params.PopulationSize*params.TotalNumRegulatoryRegionSequences()*2, params.RegulatoryRegionSize),
	}
	p.Generation = 0
	p.FirstWinnerGeneration = -1
	p.WinningGeneration = -1

	// set up the binding site targets and the initial sequences
	var matchingSequenceEntriesBitmask uint64
	p.BindingSiteTargets = make([]sequence.Sequence, params.NumRegulatoryRegions)
	p.Luca = make([]sequence.Sequence, params.NumRegulatoryRegions)
	sequenceEntries := make([]*SequenceEntry, params.TotalNumRegulatoryRegionSequences())
	for i := 0; i < params.NumRegulatoryRegions; i++ {
		sequenceEntry := p.sequenceBank.Next()
		copy(sequenceEntry.Sequence, sequence.GenerateRandomSequence(p.r, params.RegulatoryRegionSize))
		p.Luca[i] = sequenceEntry.Sequence.Clone()

		if params.IsHaploid() {
			sequenceEntries[i] = sequenceEntry
		} else {
			sequenceEntries[2*i] = sequenceEntry
			sequenceEntries[2*i+1] = sequenceEntry
		}

		for {
			p.BindingSiteTargets[i] = sequence.GenerateRandomSequence(p.r, params.BindingSiteSize)
			if params.AllowBindingSiteInInitialSequence || !sequenceEntry.Sequence.ContainsSubsequence(p.BindingSiteTargets[i]) {
				break
			}
		}
		sequenceEntry.BindingSiteTargetIndex = sequenceEntry.Sequence.SubsequenceIndex(p.BindingSiteTargets[i])
		if sequenceEntry.BindingSiteTargetIndex >= 0 {
			if params.IsHaploid() {
				sequenceEntry.MatchingBitmask = 1 << uint(i)
				matchingSequenceEntriesBitmask |= sequenceEntry.MatchingBitmask
			} else {
				sequenceEntry.MatchingBitmask = 1 << uint(2*i)
				matchingSequenceEntriesBitmask |= sequenceEntry.MatchingBitmask | (sequenceEntry.MatchingBitmask << 1)
			}
		}
	}
	luca := &Member{
		SequenceEntries:                sequenceEntries,
		MatchingSequenceEntriesBitmask: matchingSequenceEntriesBitmask,
		Fitness:                        p.FitnessLookup[matchingSequenceEntriesBitmask].Fitness,
		Winner:                         p.FitnessLookup[matchingSequenceEntriesBitmask].Winner,
	}
	p.Members = make(Members, params.PopulationSize)
	p.Scratch = make(Members, params.PopulationSize)
	if params.IsHaploid() {
		for i := 0; i < params.PopulationSize; i++ {
			//shared for optimal reuse
			p.Members[i] = luca
		}
	} else {
		for i := 0; i < params.PopulationSize; i++ {
			//chromosome swapping requires a deep copy
			//though not that we reuse the sequence from the bank until we have to mutate it
			p.Members[i] = luca.Clone()
			p.Scratch[i] = luca.Clone()
		}
	}

	p.MemberGenomeSize = params.TotalNumRegulatoryRegionSequences() * params.RegulatoryRegionSize
	p.GlobalGenomeSize = params.PopulationSize * p.MemberGenomeSize

	p.FitnessBins = FitnessBins{{Fitness: luca.Fitness, Count: params.PopulationSize, Index: 0}}

	if luca.Winner {
		p.NumWinners = params.PopulationSize
	} else {
		p.NumWinners = 0
	}

	if params.IsDiploid() {
		p.DiploidParents = make(Members, params.PopulationSize*2)
	}
	if params.GenerationMethod == GenerationMethodMultinomialDeltaStochastic {
		p.l1paCache = ComputePACache(params.PopulationSize)
	}
	return p
}

func (p *Population) HasWinningGeneration() bool {
	return p.WinningGeneration > -1
}

func (p *Population) HasMoreToRun(config PopulationRuntimeConfig) bool {
	if p.HasWinningGeneration() {
		return false
	}
	if p.Generation >= config.MaxGenerations {
		return false
	}
	return true
}

func (p *Population) captureElapsedTime() *Population {
	p.Result.TimeElapsed += time.Since(p.t)
	p.t = time.Now()
	return p
}

func (p *Population) Run(ctx context.Context, statusC <-chan chan<- PopulationStatus, runtimeConfig PopulationRuntimeConfig) {
	if p.HasWinningGeneration() {
		return
	}

	p.PopulationRuntimeConfig = runtimeConfig
	p.t = time.Now()
	defer p.captureElapsedTime()
	for ; p.Generation < p.MaxGenerations; p.Generation++ {
		if p.Generation%100_000 == 0 && p.Verbose {
			p.captureElapsedTime().Result.Emit(0, false)
		}
		if p.Generation%10_000 == 0 {
			select {
			case <-ctx.Done():
				p.captureElapsedTime()
				return
			case status := <-statusC:
				status <- PopulationStatus{
					PopulationParameters: p.PopulationParameters,
					Result:               p.captureElapsedTime().Result.Clone(),
				}
			default:
			}
		}
		if p.Generation%1_000_000 == 0 {
			runtime.GC()
		}
		if p.IsHaploid() {
			switch p.GenerationMethod {
			case GenerationMethodMultinomialDelta:
				p.NextMultinomialDeltaForHaploid()
			case GenerationMethodMultinomialDeltaStochastic:
				p.NextMultinomialDeltaStochasticForHaploid()
			case GenerationMethodMultinomialSampling:
				p.NextMultinomialSamplingForHaploid()
			}
		} else {
			p.NextMultinomialSamplingForDiploid()
		}
		if p.NumWinners > 0 && p.FirstWinnerGeneration == -1 {
			if p.Verbose {
				p.captureElapsedTime().Result.Emit(0, false)
			}
			p.FirstWinnerGeneration = p.Generation
		}
		if p.NumWinners >= p.WinningThreshold {
			p.WinningGeneration = p.Generation
			break
		}
	}
}

func (r Result) Emit(indent uint, includingWinnerInfo bool) {
	out := &strings.Builder{}
	if includingWinnerInfo || r.WinningGeneration > -1 {
		firstWinnerMessage := ""
		if r.FirstWinnerGeneration > -1 {
			firstWinnerMessage = fmt.Sprintf(" | {{coral}}First winner in generation %d{{/}}", r.FirstWinnerGeneration)
		}
		if r.WinningGeneration == -1 {
			say.Fplni(out, indent, "{{red}}No success after %d generations{{/}}"+firstWinnerMessage, r.Generation)
		} else {
			say.Fplni(out, indent, "{{green}}Success in generation {{bold}}%d{{/}} {{green}}(%.2f Myrs){{/}}"+firstWinnerMessage,
				r.WinningGeneration,
				float64(r.WinningGeneration*25)/1e6,
			)
		}
		indent++
	}
	say.Fpi(out, indent, "Generation: {{bold}}%7d{{/}}", r.Generation)
	if r.Generation > 0 {
		say.Fp(out, " Runtime: {{yellow}}{{bold}}%s{{/}} ({{yellow}}{{bold}}%s{{/}}/gen)", r.TimeElapsed.Round(time.Millisecond*100), (r.TimeElapsed / time.Duration(r.Generation)).Round(time.Nanosecond))
	}
	if r.NumWinners > 0 {
		say.Fp(out, " # Winners: {{bold}}%d{{/}}", r.NumWinners)
	}
	say.Fp(out, " # Mutations: {{bold}}%7d{{/}}", r.NumCumulativeMutations)
	if r.NumCumulativeDisallowedMutations > 0 {
		say.Fp(out, " # Disallowed Mutations: {{bold}}%7d{{/}}", r.NumCumulativeDisallowedMutations)
	}
	if r.NumCumulativeRecombinations > 0 {
		say.Fp(out, " # Recombinations: {{bold}}%7d{{/}}", r.NumCumulativeRecombinations)
	}
	if r.FitnessBins.NumNonempty() > 1 {
		say.Fp(out, "\n")
		say.Fpi(out, indent, "Fitness Bins: "+r.FitnessBins.StatusString())
	}
	fmt.Println(out.String())
}

type PersistedPopulation struct {
	PopulationParameters
	Result
	MemberSequenceEntriesBankIndices [][]int                `json:",omitempty"`
	PersistedSequenceBank            *PersistedSequenceBank `json:",omitempty"`
	RandState                        []byte                 `json:",omitempty"`
}

type MarshaledPopulation struct {
	Header []byte
	Full   []byte
}

func (p *Population) Marshal() (*MarshaledPopulation, error) {
	out := &MarshaledPopulation{}

	pp := PersistedPopulation{
		PopulationParameters: p.PopulationParameters,
		Result:               p.Result,
	}

	var err error
	out.Header, err = json.Marshal(pp)
	if err != nil {
		return nil, err
	}

	if !p.HasWinningGeneration() {
		memberSequenceEntriesBankIndices := make([][]int, p.PopulationSize)
		for i, member := range p.Members {
			memberSequenceEntriesBankIndices[i] = make([]int, len(member.SequenceEntries))
			for j, sequenceEntry := range member.SequenceEntries {
				memberSequenceEntriesBankIndices[i][j] = sequenceEntry.BankIndex
			}
		}

		randState, err := p.r.(rand.FastRand).MarshalBinary()
		if err != nil {
			return nil, err
		}

		pp.MemberSequenceEntriesBankIndices = memberSequenceEntriesBankIndices
		pp.PersistedSequenceBank = p.sequenceBank.Persist()
		pp.RandState = randState

		buf := &bytes.Buffer{}

		z, err := gzip.NewWriterLevel(buf, gzip.BestCompression)
		if err != nil {
			return nil, err
		}

		err = json.NewEncoder(z).Encode(pp)
		if err != nil {
			return nil, err
		}

		err = z.Close()
		if err != nil {
			return nil, err
		}

		out.Full = buf.Bytes()
	}

	return out, nil
}
func UnmarshalPopulation(marshaled *MarshaledPopulation) (*Population, error) {
	if len(marshaled.Full) == 0 {
		var pp PersistedPopulation
		json.Unmarshal(marshaled.Header, &pp)
		return &Population{
			PopulationParameters: pp.PopulationParameters,
			Result:               pp.Result,
		}, nil
	}

	z, err := gzip.NewReader(bytes.NewReader(marshaled.Full))
	if err != nil {
		return nil, err
	}
	defer z.Close()
	var pp PersistedPopulation
	err = json.NewDecoder(z).Decode(&pp)
	if err != nil {
		return nil, err
	}

	p := &Population{
		PopulationParameters: pp.PopulationParameters,
		Result:               pp.Result,
	}

	r, err := rand.UnmarshalFastRand(pp.RandState)
	if err != nil {
		return nil, err
	}

	p.r = r
	p.FitnessLookup = GenerateFitnessLookup(pp.PopulationParameters)
	p.sequenceBank = FromPersistedSequenceBank(pp.PersistedSequenceBank)
	if p.GenerationMethod == GenerationMethodMultinomialDeltaStochastic {
		p.l1paCache = ComputePACache(pp.PopulationParameters.PopulationSize)
	}

	p.Members = make(Members, p.PopulationSize)
	p.Scratch = make(Members, p.PopulationSize)
	if pp.IsDiploid() {
		p.DiploidParents = make(Members, pp.PopulationSize*2)
	}
	for i, memberSequenceEntriesBankIndices := range pp.MemberSequenceEntriesBankIndices {
		sequenceEntries := make([]*SequenceEntry, len(memberSequenceEntriesBankIndices))
		matchingSequenceEntriesBitmask := uint64(0)
		if pp.IsHaploid() {
			for j, bankIndex := range memberSequenceEntriesBankIndices {
				sequenceEntries[j] = p.sequenceBank.entries[bankIndex]
				matchingSequenceEntriesBitmask |= sequenceEntries[j].MatchingBitmask
			}
		} else {
			for j, bankIndex := range memberSequenceEntriesBankIndices {
				sequenceEntries[j] = p.sequenceBank.entries[bankIndex]
				matchingSequenceEntriesBitmask |= (sequenceEntries[j].MatchingBitmask << j % 2)
			}
		}

		p.Members[i] = &Member{
			SequenceEntries:                sequenceEntries,
			MatchingSequenceEntriesBitmask: matchingSequenceEntriesBitmask,
			Fitness:                        p.FitnessLookup[matchingSequenceEntriesBitmask].Fitness,
			Winner:                         p.FitnessLookup[matchingSequenceEntriesBitmask].Winner,
		}
		p.Scratch[i] = &Member{SequenceEntries: make([]*SequenceEntry, len(memberSequenceEntriesBankIndices))}
	}
	return p, nil
}
