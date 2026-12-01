package cli

import (
	"errors"
	"fmt"
	"os/exec"
)

type ErrorKind string

const (
	ErrInvalidCommand  ErrorKind = "INVALID_COMMAND"
	ErrInvalidArgument ErrorKind = "INVALID_ARGUMENT"
	ErrMissingArgument ErrorKind = "MISSING_ARGUMENT"
	ErrExecution       ErrorKind = "EXECUTION_FAILED"
)

type CLIError struct {
	Kind    ErrorKind
	Message string
	Hint    string
}

func (e *CLIError) Error() string {
	return e.Message
}

func newCLIError(kind ErrorKind, message, hint string) error {
	return &CLIError{
		Kind:    kind,
		Message: message,
		Hint:    hint,
	}
}

func handleError(err error) {
	if err == nil {
		return
	}

	var cliErr *CLIError
	if errors.As(err, &cliErr) {
		Error(string(cliErr.Kind) + ": " + cliErr.Message)

		if cliErr.Hint != "" {
			Info("HINT: " + cliErr.Hint)
		}
		return
	}

	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		Error(err.Error())
		Info(fmt.Sprintf("Process exited with status code %d.", exitErr.ExitCode()))
		return
	}

	Error(err.Error())
}
