package network

import (
	"os/exec"
	"strings"
)

// CommandExecutor interface for executing system commands
type CommandExecutor interface {
	Execute(name string, args ...string) (string, error)
}

// RealCommandExecutor executes actual system commands
type RealCommandExecutor struct{}

// Execute runs a command and returns its output
func (r *RealCommandExecutor) Execute(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	output, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(output)), err
}

var executor CommandExecutor = &RealCommandExecutor{}

// SetExecutor sets the command executor (for testing)
func SetExecutor(e CommandExecutor) {
	executor = e
}

// ResetExecutor resets to the real command executor
func ResetExecutor() {
	executor = &RealCommandExecutor{}
}
