package population

import "fmt"

type PopulationRuntimeConfig struct {
	MaxGenerations int
	Verbose        bool
}

func DefaultPopulationRuntimeConfig() PopulationRuntimeConfig {
	return PopulationRuntimeConfig{
		MaxGenerations: 50_000_000,
		Verbose:        false,
	}
}

func (p PopulationRuntimeConfig) WithMaxGenerations(value int) PopulationRuntimeConfig {
	p.MaxGenerations = value
	return p
}

func (p PopulationRuntimeConfig) WithVerbose(value bool) PopulationRuntimeConfig {
	p.Verbose = value
	return p
}

func (p PopulationRuntimeConfig) Encode() string {
	return fmt.Sprintf("/MG%d", p.MaxGenerations)
}
