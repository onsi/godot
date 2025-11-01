package main

import (
	"github.com/onsi/godot/commands"
	"github.com/onsi/say"
)

func main() {

	executable := say.Executable{
		Name:          "godot",
		CommandGroups: commands.BuildCommands(),
	}

	say.Invoke(executable)
}
