package commands

import "github.com/onsi/say"

func BuildCommands() []say.CommandGroup {
	return []say.CommandGroup{
		{
			Name:        "Waiting Times",
			Description: "Waiting Times Simulations",
			Commands: []say.Command{
				GenerateRunCommand(),
				GenerateRunSuitesCommand(),
				GenerateListSuitesCommand(),
				GenerateSuiteStatusCommand(),
				GenerateExportSuitesCommand(),
				GenerateImportTheoryResultscommand(),
			},
		},

		{
			Name:        "Parallel Execution",
			Description: "Internal commands for spinning up and managing remote workers",
			Commands: []say.Command{
				GenerateRouteCommand(),
				GenerateServeCommand(),
			},
		},

		{
			Name:        "Debug",
			Description: "Lower level tools for working with the database",
			Commands: []say.Command{
				GenerateListAllKeysCommand(),
				GenerateDeleteSuiteCommand(),
			},
		},
	}
}
