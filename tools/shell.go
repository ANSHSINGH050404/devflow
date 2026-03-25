package tools

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// ShellResult holds the result of a shell command
type ShellResult struct {
	Command  string
	Stdout   string
	Stderr   string
	ExitCode int
	Duration time.Duration
}

// RunCommand executes a shell command with a timeout
func RunCommand(command string, dir string) (*ShellResult, error) {
	start := time.Now()

	parts := strings.Fields(command)
	if len(parts) == 0 {
		return nil, fmt.Errorf("empty command")
	}

	cmd := exec.Command(parts[0], parts[1:]...)
	if dir != "" {
		cmd.Dir = dir
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	duration := time.Since(start)

	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		}
	}

	return &ShellResult{
		Command:  command,
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
		ExitCode: exitCode,
		Duration: duration,
	}, nil
}

// FormatResult returns a human-readable summary of the shell result
func (r *ShellResult) FormatResult() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("$ %s (%.2fs)\n", r.Command, r.Duration.Seconds()))
	if r.Stdout != "" {
		sb.WriteString(r.Stdout)
	}
	if r.Stderr != "" {
		sb.WriteString(fmt.Sprintf("[stderr]: %s", r.Stderr))
	}
	if r.ExitCode != 0 {
		sb.WriteString(fmt.Sprintf("[exit code: %d]\n", r.ExitCode))
	}
	return sb.String()
}
