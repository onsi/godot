package population

import (
	"fmt"
	"math"
	"strings"
)

type GenerationMethod string

const (
	GenerationMethodMultinomialDelta           = "multinomial-delta"
	GenerationMethodMultinomialSampling        = "multinomial-sampling"
	GenerationMethodMultinomialDeltaStochastic = "multinomial-delta-stochastic"
)

type FitnessMethod string

const (
	FitnessMethodAdditive              = FitnessMethod("+")  //f = BaseFitnessLevel + FitnessGainPerRegulatoryRegion * matches
	FitnessMethodMultiplicative        = FitnessMethod("*")  // f= MultiplicativeFitnessGain ^ matches
	FitnessMethodNecessaryCoordination = FitnessMethod("NC") // f= NecessaryCoordinationFitnessGain if matches == NumRegulatoryRegions else 1.0
)

/*
When performing diploid recombination we identify an individual and regulatory region that will undergo recombination.  We then pick a random index, iNuc, into that region at which the cross-over occurs.  Call the existing sequences seq1.  We pick the appropriate parent sequence, seq2, to recombine into seq1 at iNuc   How we then perform the recombination is governed by this parameter.

DiploidRecombinationStochasticityNone:

	We simply do seq1[0:iNuc] + seq2[iNuc:] to create the new sequence

DiploidRecombinationStochasticityFull:

	We pick a random window into seq1 of length iNuc to form the left hand side of the product
	We also pick a random window into seq2 of length L-iNuc to form the right hand side of the product

DiploidRecombinationStochasticityAnchored:

	We pick a random window into seq1 of lenght iNuc to form the left hand side of the product
	However we always use seq2[iNuc:]

	The rationale here is that the regulatory region is the L nucleotides upstream of the gene in question.  So if recombination occurs we anchor down to seq2 to model remaining within 1000 nucleotides of the gene.

DiploidRecombinationStochasticityNone generates very little novelty.
DiploidRecombinationStochasticityFull gerenates substantial novelty at the cleave-point
DiploidRecombinationStochasticityAnchored is in-between
*/
type DiploidRecombinationStochasticityType uint8

const (
	DiploidRecombinationStochasticityNone DiploidRecombinationStochasticityType = iota
	DiploidRecombinationStochasticityFull
	DiploidRecombinationStochasticityAnchored
)

/*
DiploidExpression controls both the fitness computation and winning status for diploid populations.

DiploidExpressionDominant: if at least one odd/even regulatory region pair has the target then this
region matches and contributes to the fitness calculation.  If all pairs have at least one match we have a winner.

DiploidExpressionRecessive: both odd and even regulatory region pairs must have the target
for this region to contribute to the fitness calculation.  All regulatory regions must match their targets for us to have a winner.

DiploidExpressionMultiplicativeRecessive: we calculate the dominant fitness and the recessive
fitness and multiply them together.  All regulatory regions must match their targets for us to have a winner.
*/

type DiploidExpression string

const (
	DiploidExpressionDominant                DiploidExpression = "dominant"
	DiploidExpressionRecessive               DiploidExpression = "recessive"
	DiploidExpressionMultiplicativeRecessive DiploidExpression = "multiplicative-recessive"
	DipliodExpressionCodominantRecessive     DiploidExpression = "codominant-recessive"
)

type PopulationParameters struct {
	Version int

	DiploidPopulation                 bool
	GenerationMethod                  GenerationMethod
	GenerationsToApplyDeltaCorrection int //set to 0 to avoid applying correction
	AllowBindingSiteInInitialSequence bool
	MutationRate                      float64
	DiploidRecombinationRate          float64
	DiploidRecombinationStochasticity DiploidRecombinationStochasticityType
	PopulationSize                    int
	NumRegulatoryRegions              int
	RegulatoryRegionSize              int
	BindingSiteSize                   int

	FitnessMethod                    FitnessMethod
	BaseFitnessLevel                 int
	FitnessGainPerRegulatoryRegion   int
	MultiplicativeFitnessGain        float64
	NecessaryCoordinationFitnessGain float64
	DiploidExpression                DiploidExpression

	WinningThreshold      int
	Seed                  uint64
	DisallowBackMutations bool
	RequireFixedOrder     bool
}

func DefaultPopulationParameters() PopulationParameters {
	return PopulationParameters{
		Version: 2,

		GenerationMethod:                  GenerationMethodMultinomialDelta,
		GenerationsToApplyDeltaCorrection: 1_000,
		AllowBindingSiteInInitialSequence: false,
		MutationRate:                      1e-8,
		DiploidRecombinationRate:          1e-8,
		DiploidRecombinationStochasticity: DiploidRecombinationStochasticityNone,
		PopulationSize:                    10_000,
		NumRegulatoryRegions:              3,
		RegulatoryRegionSize:              1_000,
		BindingSiteSize:                   6,
		FitnessMethod:                     FitnessMethodAdditive,
		BaseFitnessLevel:                  1,
		FitnessGainPerRegulatoryRegion:    1,
		MultiplicativeFitnessGain:         0,
		NecessaryCoordinationFitnessGain:  0,
		DiploidExpression:                 DiploidExpressionDominant,
		WinningThreshold:                  1,
		Seed:                              17,
		DisallowBackMutations:             false,
		RequireFixedOrder:                 false,
	}
}

func DecodePopulationParameters(encoded string) (PopulationParameters, error) {
	if len(encoded) == 0 || encoded[0] != '/' {
		return PopulationParameters{}, fmt.Errorf("invalid encoded string")
	}
	p := DefaultPopulationParameters()
	parts := strings.Split(encoded[1:], "/")

	for _, part := range parts {
		switch {
		case part == "haploid":
			p.DiploidPopulation = false
		case part == "diploid":
			p.DiploidPopulation = true
		case part == "multinomial-delta":
			p.GenerationMethod = GenerationMethodMultinomialDelta
		case part == "multinomial-sampling":
			p.GenerationMethod = GenerationMethodMultinomialSampling
		case part == "multinomial-delta-stochastic":
			p.GenerationMethod = GenerationMethodMultinomialDeltaStochastic
		case part == "BT":
			p.AllowBindingSiteInInitialSequence = true
		case part == "BF":
			p.AllowBindingSiteInInitialSequence = false
		case part == "ɣ0":
			p.DisallowBackMutations = true
		case part == "ɣ1":
			p.DisallowBackMutations = false
		case part == "OF":
			p.RequireFixedOrder = true
		case part == "OA":
			p.RequireFixedOrder = false
		case part == "dominant":
			p.DiploidExpression = DiploidExpressionDominant
		case part == "recessive":
			p.DiploidExpression = DiploidExpressionRecessive
		case part == "multiplicative-recessive":
			p.DiploidExpression = DiploidExpressionMultiplicativeRecessive
		case part == "codominant-recessive":
			p.DiploidExpression = DipliodExpressionCodominantRecessive
		default:
			var err error
			if strings.HasPrefix(part, "v") {
				_, err = fmt.Sscanf(part, "v%d", &(p.Version))
			} else if strings.HasPrefix(part, "C") {
				_, err = fmt.Sscanf(part, "C%d", &(p.GenerationsToApplyDeltaCorrection))
			} else if strings.HasPrefix(part, "S") {
				_, err = fmt.Sscanf(part, "S%d", &(p.Seed))
			} else if strings.HasPrefix(part, "μ") {
				_, err = fmt.Sscanf(part, "μ%e", &(p.MutationRate))
			} else if strings.HasPrefix(part, "DRF") {
				_, err = fmt.Sscanf(part, "DRF%e", &(p.DiploidRecombinationRate))
				p.DiploidRecombinationStochasticity = DiploidRecombinationStochasticityFull
			} else if strings.HasPrefix(part, "DRA") {
				_, err = fmt.Sscanf(part, "DRA%e", &(p.DiploidRecombinationRate))
				p.DiploidRecombinationStochasticity = DiploidRecombinationStochasticityAnchored
			} else if strings.HasPrefix(part, "DR") {
				_, err = fmt.Sscanf(part, "DR%e", &(p.DiploidRecombinationRate))
				p.DiploidRecombinationStochasticity = DiploidRecombinationStochasticityNone
			} else if strings.HasPrefix(part, "N") {
				_, err = fmt.Sscanf(part, "N%d", &(p.PopulationSize))
			} else if strings.HasPrefix(part, "m") {
				_, err = fmt.Sscanf(part, "m%d", &(p.NumRegulatoryRegions))
			} else if strings.HasPrefix(part, "L") {
				_, err = fmt.Sscanf(part, "L%d", &(p.RegulatoryRegionSize))
			} else if strings.HasPrefix(part, "W") {
				_, err = fmt.Sscanf(part, "W%d", &(p.BindingSiteSize))
			} else if strings.HasPrefix(part, "F+") {
				p.FitnessMethod = FitnessMethodAdditive
				_, err = fmt.Sscanf(part, "F+%d+%d", &(p.BaseFitnessLevel), &(p.FitnessGainPerRegulatoryRegion))
			} else if strings.HasPrefix(part, "F*") {
				p.FitnessMethod = FitnessMethodMultiplicative
				_, err = fmt.Sscanf(part, "F*%f", &(p.MultiplicativeFitnessGain))
			} else if strings.HasPrefix(part, "FNC") {
				p.FitnessMethod = FitnessMethodNecessaryCoordination
				_, err = fmt.Sscanf(part, "FNC%f", &(p.NecessaryCoordinationFitnessGain))
			} else if strings.HasPrefix(part, "T") {
				_, err = fmt.Sscanf(part, "T%d", &(p.WinningThreshold))
			} else {
				err = fmt.Errorf("unknown part: %s", part)
			}
			if err != nil {
				return p, fmt.Errorf("invalid part: %s; %w", part, err)
			}
		}
	}
	return p, nil
}

func (p PopulationParameters) Encode() string {
	out := []string{""}
	if p.DiploidPopulation {
		out = append(out, "diploid")
	} else {
		out = append(out, "haploid")
	}
	out = append(out, fmt.Sprintf("v%d", p.Version))
	out = append(out, string(p.GenerationMethod))
	if p.GenerationMethod == GenerationMethodMultinomialDelta {
		out = append(out, fmt.Sprintf("C%d", p.GenerationsToApplyDeltaCorrection))
	}
	out = append(out, fmt.Sprintf("S%d", p.Seed))
	if p.AllowBindingSiteInInitialSequence {
		out = append(out, "BT")
	} else {
		out = append(out, "BF")
	}
	out = append(out, fmt.Sprintf("μ%e", p.MutationRate))
	if p.IsDiploid() {
		switch p.DiploidRecombinationStochasticity {
		case DiploidRecombinationStochasticityNone:
			out = append(out, fmt.Sprintf("DR%e", p.DiploidRecombinationRate))
		case DiploidRecombinationStochasticityFull:
			out = append(out, fmt.Sprintf("DRF%e", p.DiploidRecombinationRate))
		case DiploidRecombinationStochasticityAnchored:
			out = append(out, fmt.Sprintf("DRA%e", p.DiploidRecombinationRate))
		}
		switch p.DiploidExpression {
		case DiploidExpressionDominant:
			out = append(out, "dominant")
		case DiploidExpressionRecessive:
			out = append(out, "recessive")
		case DiploidExpressionMultiplicativeRecessive:
			out = append(out, "multiplicative-recessive")
		case DipliodExpressionCodominantRecessive:
			out = append(out, "codominant-recessive")
		}
	}
	out = append(out, fmt.Sprintf("N%d", p.PopulationSize))
	out = append(out, fmt.Sprintf("m%d", p.NumRegulatoryRegions))
	out = append(out, fmt.Sprintf("L%d", p.RegulatoryRegionSize))
	out = append(out, fmt.Sprintf("W%d", p.BindingSiteSize))
	if p.FitnessMethod == FitnessMethodAdditive {
		out = append(out, fmt.Sprintf("F+%d+%d", p.BaseFitnessLevel, p.FitnessGainPerRegulatoryRegion))
	} else if p.FitnessMethod == FitnessMethodMultiplicative {
		out = append(out, fmt.Sprintf("F*%.6f", p.MultiplicativeFitnessGain))
	} else if p.FitnessMethod == FitnessMethodNecessaryCoordination {
		out = append(out, fmt.Sprintf("FNC%.6f", p.NecessaryCoordinationFitnessGain))
	}
	if p.DisallowBackMutations {
		out = append(out, "ɣ0")
	} else {
		out = append(out, "ɣ1")
	}
	if p.RequireFixedOrder {
		out = append(out, "OF")
	} else {
		out = append(out, "OA")
	}
	out = append(out, fmt.Sprintf("T%d", p.WinningThreshold))
	return strings.Join(out, "/")
}

func (p PopulationParameters) HeaderKey() string {
	return p.Encode()
}

func (p PopulationParameters) FullKey() string {
	return p.Encode() + "/full"
}

func (p PopulationParameters) WithDiploidPopulation() PopulationParameters {
	p.DiploidPopulation = true
	return p
}

func (p PopulationParameters) WithDiploidBoolean(diploid bool) PopulationParameters {
	p.DiploidPopulation = diploid
	return p
}

func (p PopulationParameters) WithGenerationMethod(method GenerationMethod) PopulationParameters {
	p.GenerationMethod = method
	return p
}

func (p PopulationParameters) WithGenerationsToApplyDeltaCorrection(value int) PopulationParameters {
	p.GenerationsToApplyDeltaCorrection = value
	return p
}

func (p PopulationParameters) WithAllowBindingSiteInInitialSequence(value bool) PopulationParameters {
	p.AllowBindingSiteInInitialSequence = value
	return p
}

func (p PopulationParameters) WithMutationRate(value float64) PopulationParameters {
	p.MutationRate = value
	return p
}

func (p PopulationParameters) WithDiploidRecombinationRate(value float64) PopulationParameters {
	p.DiploidRecombinationRate = value
	return p
}

func (p PopulationParameters) WithDiploidRecombinationStochasticity(value DiploidRecombinationStochasticityType) PopulationParameters {
	p.DiploidRecombinationStochasticity = value
	return p
}

func (p PopulationParameters) WithDiploidExpression(diploidExpression DiploidExpression) PopulationParameters {
	p.DiploidExpression = diploidExpression
	return p
}

func (p PopulationParameters) WithPopulationSize(value int) PopulationParameters {
	p.PopulationSize = value
	return p
}

func (p PopulationParameters) WithNumRegulatoryRegions(value int) PopulationParameters {
	p.NumRegulatoryRegions = value
	return p
}

func (p PopulationParameters) WithRegulatoryRegionSize(value int) PopulationParameters {
	p.RegulatoryRegionSize = value
	return p
}

func (p PopulationParameters) WithBindingSiteSize(value int) PopulationParameters {
	p.BindingSiteSize = value
	return p
}

func (p PopulationParameters) WithBaseFitnessLevel(value int) PopulationParameters {
	p.FitnessMethod = FitnessMethodAdditive
	p.BaseFitnessLevel = value
	return p
}

func (p PopulationParameters) WithFitnessGainPerRegulatoryRegion(value int) PopulationParameters {
	p.FitnessMethod = FitnessMethodAdditive
	p.FitnessGainPerRegulatoryRegion = value
	return p
}

func (p PopulationParameters) WithMultiplicativeFitnessGain(value float64) PopulationParameters {
	p.FitnessMethod = FitnessMethodMultiplicative
	p.MultiplicativeFitnessGain = value
	return p
}

func (p PopulationParameters) WithNecessaryCoordinationFitnessGain(value float64) PopulationParameters {
	p.FitnessMethod = FitnessMethodNecessaryCoordination
	p.NecessaryCoordinationFitnessGain = value
	return p
}

func (p PopulationParameters) WithWinningThreshold(value int) PopulationParameters {
	p.WinningThreshold = value
	return p
}

func (p PopulationParameters) WithSeed(value uint64) PopulationParameters {
	p.Seed = value
	return p
}

func (p PopulationParameters) WithDisallowBackMutations(value bool) PopulationParameters {
	p.DisallowBackMutations = value
	return p
}

func (p PopulationParameters) WithRequireFixedOrder(value bool) PopulationParameters {
	p.RequireFixedOrder = value
	return p
}

func (p PopulationParameters) IsHaploid() bool {
	return !p.DiploidPopulation
}

func (p PopulationParameters) IsDiploid() bool {
	return p.DiploidPopulation
}

func (p PopulationParameters) TotalNumRegulatoryRegionSequences() int {
	if p.DiploidPopulation {
		return p.NumRegulatoryRegions * 2
	}
	return p.NumRegulatoryRegions
}

func (s PopulationParameters) Validate() error {
	if s.IsDiploid() && s.DisallowBackMutations {
		return fmt.Errorf("DisallowBackMutations is not (yet?) supported for diploid populations")
	}
	if s.IsDiploid() && s.RequireFixedOrder {
		return fmt.Errorf("RequireFixedOrder is not (yet?) supported for diploid populations")
	}
	if s.MutationRate < 0 || s.MutationRate > 1 {
		return fmt.Errorf("MutationRate must be between 0 and 1")
	}
	if s.IsDiploid() && (s.DiploidRecombinationRate < 0 || s.DiploidRecombinationRate > 1) {
		return fmt.Errorf("DiploidRecombinationRate must be between 0 and 1")
	}
	if s.PopulationSize >= math.MaxUint16 {
		return fmt.Errorf("PopulationSize must be less than %d", math.MaxUint16)
	}
	if s.NumRegulatoryRegions < 1 || s.NumRegulatoryRegions > 10 {
		return fmt.Errorf("NumRegulatoryRegions must be between 1 and 10")
	}
	if s.RegulatoryRegionSize < 100 || s.RegulatoryRegionSize > 1000 {
		return fmt.Errorf("SequenceSize must be between 100 and 1000")
	}
	if s.BindingSiteSize < 4 || s.BindingSiteSize > 10 {
		return fmt.Errorf("BindingSiteSize must be between 4 and 10")
	}

	return nil
}
