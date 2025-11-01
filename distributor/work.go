package distributor

import (
	"fmt"

	"github.com/onsi/godot/population"
)

var errCancelled = fmt.Errorf("cancelled")

type Work struct {
	ExperimentName      string
	Parameters          population.PopulationParameters
	Config              population.PopulationRuntimeConfig
	MarshaledPopulation *population.MarshaledPopulation
}

type Result struct {
	Worker              int
	ExperimentName      string
	Parameters          population.PopulationParameters
	Result              population.Result
	MarshaledPopulation *population.MarshaledPopulation
	Err                 error
}
