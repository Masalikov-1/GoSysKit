package cli

import "fmt"

type Command struct {
	Name       string
	Subcommand string
	Args       []string
}

func Parse(args []string) (Command, error) {
	if len(args) == 0 {
		return Command{}, fmt.Errorf("no command provided")
	}

	command := Command{
		Name: args[0],
	}

	// Process commands have a subcommand.
	if command.Name == "process" {
		if len(args) < 2 {
			return command, nil
		}

		command.Subcommand = args[1]
		command.Args = args[2:]

		return command, nil
	}

	// Preserve remaining arguments for the dispatcher.
	command.Args = args[1:]

	return command, nil
}
