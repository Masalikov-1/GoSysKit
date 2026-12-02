package cli

import (
	"os"

	"github.com/Masalikov-1/GoSysKit/internal/config"
	"github.com/Masalikov-1/GoSysKit/internal/filesystem"
	"github.com/Masalikov-1/GoSysKit/internal/monitor"
	"github.com/Masalikov-1/GoSysKit/internal/process"
	"github.com/Masalikov-1/GoSysKit/internal/system"
)

func Run() {
	command, err := Parse(os.Args[1:])
	if err != nil {
		handleError(newCLIError(
			ErrInvalidArgument,
			err.Error(),
			"Use 'gsyskit help' to see available commands.",
		))
		showHelp("")
		return
	}

	switch command.Name {
	case "system":
		if len(command.Args) > 0 {
			handleError(newCLIError(
				ErrInvalidArgument,
				"System command does not accept arguments.",
				"Usage: gsyskit system",
			))
			return
		}
		system.Inspect()

	case "files":
		if len(command.Args) > 0 {
			handleError(newCLIError(
				ErrInvalidArgument,
				"Files command does not accept arguments.",
				"Usage: gsyskit files",
			))
			return
		}
		filesystem.Explore()

	case "process":
		switch command.Subcommand {
		case "self":
			if len(command.Args) > 0 {
				handleError(newCLIError(
					ErrInvalidArgument,
					"Process self does not accept arguments.",
					"Usage: gsyskit process self",
				))
				return
			}
			process.InspectSelf()

		case "list":
			if len(command.Args) > 0 {
				handleError(newCLIError(
					ErrInvalidArgument,
					"Process list does not accept arguments.",
					"Usage: gsyskit process list",
				))
				return
			}
			process.Explore()

		case "exec":
			if len(command.Args) == 0 {
				handleError(newCLIError(
					ErrMissingArgument,
					"Missing command for process exec.",
					"Usage: gsyskit process exec <command>",
				))
				return
			}

			if err := process.Execute(
				command.Args[0],
				command.Args[1:]...,
			); err != nil {
				handleError(err)
			}

		case "":
			showHelp("process")

		default:
			handleError(newCLIError(
				ErrInvalidCommand,
				"Unknown process command: "+command.Subcommand,
				"Available commands: self, list, exec.",
			))
			showHelp("process")
		}

	case "exec":
		if len(command.Args) == 0 {
			handleError(newCLIError(
				ErrMissingArgument,
				"Missing command for exec.",
				"Usage: gsyskit exec <command>",
			))
			return
		}

		if err := process.Execute(
			command.Args[0],
			command.Args[1:]...,
		); err != nil {
			handleError(err)
		}

	case "monitor":
		if len(command.Args) == 0 {
			monitor.Inspect()
		} else if len(command.Args) == 1 &&
			command.Args[0] == "--watch" {
			monitor.Watch()
		} else {
			handleError(newCLIError(
				ErrInvalidArgument,
				"Invalid monitor option.",
				"Usage: gsyskit monitor [--watch]",
			))
			showHelp("monitor")
		}

	case "hardware":
		runHardware(command.Args)

	case "network":
		runNetwork(command.Args)

	case "config":
		if len(command.Args) > 0 {
			handleError(newCLIError(
				ErrInvalidArgument,
				"Config command does not accept arguments.",
				"Usage: gsyskit config",
			))
			return
		}
		showConfig()

	case "build":
		if len(command.Args) > 0 {
			handleError(newCLIError(
				ErrInvalidArgument,
				"Build command does not accept arguments.",
				"Usage: gsyskit build",
			))
			return
		}
		showBuildInfo()

	case "version":
		if len(command.Args) > 0 {
			handleError(newCLIError(
				ErrInvalidArgument,
				"Version command does not accept arguments.",
				"Usage: gsyskit version",
			))
			return
		}
		showVersion()

	case "help":
		topic := ""
		if len(command.Args) > 0 {
			topic = command.Args[0]
		}
		showHelp(topic)

	default:
		handleError(newCLIError(
			ErrInvalidCommand,
			"Unknown command: "+command.Name,
			"Use 'gsyskit help' to see available commands.",
		))
		showHelp("")
	}
}

// Keep the config package referenced by the CLI integration.
var _ = config.Default
