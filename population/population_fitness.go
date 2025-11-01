package population

import "math"

type FitnessAndWinner struct {
	Fitness float64
	Winner  bool
}

func GenerateFitnessLookup(p PopulationParameters) []*FitnessAndWinner {
	num := 1
	if p.DiploidPopulation {
		for j := 0; j < p.NumRegulatoryRegions*2; j++ {
			num += (1 << j)
		}
	} else {
		for j := 0; j < p.NumRegulatoryRegions; j++ {
			num += (1 << j)
		}
	}

	fitnessLookup := make([]*FitnessAndWinner, num)
	for i := 0; i < num; i++ {
		fitnessLookup[i] = computeFitnessAndWinnerForBitmask(p, uint64(i))
	}
	return fitnessLookup
}

func computeFitnessAndWinnerForBitmask(p PopulationParameters, bitmask uint64) *FitnessAndWinner {
	result := &FitnessAndWinner{
		Fitness: 0.0,
		Winner:  true,
	}
	m := p.NumRegulatoryRegions
	if p.DiploidPopulation {
		hits_with_both := 0
		hits_with_at_least_one := 0
		for j := 0; j < 2*m; j += 2 {
			if (bitmask&(1<<uint(j))) > 0 && (bitmask&(1<<uint(j+1))) > 0 {
				hits_with_both++
			}
			if (bitmask&(1<<uint(j))) > 0 || (bitmask&(1<<uint(j+1))) > 0 {
				hits_with_at_least_one++
			}
		}

		switch p.DiploidExpression {
		case DiploidExpressionRecessive:
			result.Winner = (hits_with_both == m)
			switch p.FitnessMethod {
			case FitnessMethodAdditive:
				result.Fitness = float64(p.BaseFitnessLevel) + float64(hits_with_both)*float64(p.FitnessGainPerRegulatoryRegion)
			case FitnessMethodMultiplicative:
				result.Fitness = math.Pow(p.MultiplicativeFitnessGain, float64(hits_with_both))
			case FitnessMethodNecessaryCoordination:
				result.Fitness = 1.0
				if result.Winner {
					result.Fitness = p.NecessaryCoordinationFitnessGain
				}
			}
		case DiploidExpressionDominant:
			result.Winner = (hits_with_at_least_one == m)
			switch p.FitnessMethod {
			case FitnessMethodAdditive:
				result.Fitness = float64(p.BaseFitnessLevel) + float64(hits_with_at_least_one)*float64(p.FitnessGainPerRegulatoryRegion)
			case FitnessMethodMultiplicative:
				result.Fitness = math.Pow(p.MultiplicativeFitnessGain, float64(hits_with_at_least_one))
			case FitnessMethodNecessaryCoordination:
				result.Fitness = 1.0
				if result.Winner {
					result.Fitness = p.NecessaryCoordinationFitnessGain
				}
			}
		case DiploidExpressionMultiplicativeRecessive, DipliodExpressionCodominantRecessive:
			//result.Winner is determined assuming recessive expression
			result.Winner = (hits_with_both == m)

			var fitnessDominant, fitnessRecessive float64
			switch p.FitnessMethod {
			case FitnessMethodAdditive:
				fitnessRecessive = float64(p.BaseFitnessLevel) + float64(hits_with_both)*float64(p.FitnessGainPerRegulatoryRegion)
				fitnessDominant = float64(p.BaseFitnessLevel) + float64(hits_with_at_least_one)*float64(p.FitnessGainPerRegulatoryRegion)
			case FitnessMethodMultiplicative:
				fitnessRecessive = math.Pow(p.MultiplicativeFitnessGain, float64(hits_with_both))
				fitnessDominant = math.Pow(p.MultiplicativeFitnessGain, float64(hits_with_at_least_one))
			case FitnessMethodNecessaryCoordination:
				fitnessRecessive, fitnessDominant = 1.0, 1.0
				if hits_with_both == m {
					fitnessRecessive = p.NecessaryCoordinationFitnessGain
				}
				if hits_with_at_least_one == m {
					fitnessDominant = p.NecessaryCoordinationFitnessGain
				}
			}
			switch p.DiploidExpression {
			case DiploidExpressionMultiplicativeRecessive:
				result.Fitness = fitnessDominant * fitnessRecessive
			case DipliodExpressionCodominantRecessive:
				result.Fitness = (fitnessDominant + fitnessRecessive) / 2.0
			}
		}
	} else {
		switch p.FitnessMethod {
		case FitnessMethodAdditive:
			result.Fitness = float64(p.BaseFitnessLevel)
			for j := 0; j < m; j++ {
				if (bitmask & (1 << uint(j))) > 0 {
					result.Fitness += float64(p.FitnessGainPerRegulatoryRegion)
				} else {
					result.Winner = false
					if p.RequireFixedOrder {
						break
					}
				}
			}
		case FitnessMethodMultiplicative:
			result.Fitness = 1.0
			for j := 0; j < m; j++ {
				if (bitmask & (1 << uint(j))) > 0 {
					result.Fitness *= p.MultiplicativeFitnessGain
				} else {
					result.Winner = false
					if p.RequireFixedOrder {
						break
					}
				}
			}
		case FitnessMethodNecessaryCoordination:
			result.Fitness = p.NecessaryCoordinationFitnessGain
			for j := 0; j < m; j++ {
				if (bitmask & (1 << uint(j))) <= 0 {
					result.Fitness = 1.0
					result.Winner = false
					break
				}
			}
		}
	}
	return result
}
