// Package executor provides command execution infrastructure.
package executor

import (
	"context"
	"errors"
	"os/exec"
	"runtime"
	"testing"

	"github.com/gizzahub/gzh-cli-package-manager/pkg/application/port/output"
)

// mockLogger implements output.Logger for testing.
type mockLogger struct{}

func (m *mockLogger) Debug(_ context.Context, _ string, _ ...output.Field)          {}
func (m *mockLogger) Info(_ context.Context, _ string, _ ...output.Field)           {}
func (m *mockLogger) Warn(_ context.Context, _ string, _ ...output.Field)           {}
func (m *mockLogger) Error(_ context.Context, _ string, _ error, _ ...output.Field) {}

func TestShellExecutor_Execute(t *testing.T) {
	tests := []struct {
		name        string
		command     string
		args        []string
		wantSuccess bool
		wantErr     bool
	}{
		{
			name:        "successful echo command",
			command:     "echo",
			args:        []string{"hello"},
			wantSuccess: true,
			wantErr:     false,
		},
		{
			name:        "command not found",
			command:     "nonexistentcommand12345",
			args:        []string{},
			wantSuccess: false,
			wantErr:     true,
		},
		{
			name:        "false command (exit code 1)",
			command:     getFalseCommand(),
			args:        []string{},
			wantSuccess: false,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			executor := NewShellExecutor(&mockLogger{})
			result, err := executor.Execute(context.Background(), tt.command, tt.args...)

			if (err != nil) != tt.wantErr {
				t.Errorf("Execute() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if result == nil {
				t.Error("Execute() result is nil")
				return
			}

			if result.Success != tt.wantSuccess {
				t.Errorf("Execute() success = %v, want %v", result.Success, tt.wantSuccess)
			}

			if tt.wantSuccess && result.ExitCode != 0 {
				t.Errorf("Execute() exit code = %d, want 0", result.ExitCode)
			}
		})
	}
}

func TestShellExecutor_ExecuteWithInput(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		command     string
		args        []string
		wantSuccess bool
		wantErr     bool
	}{
		{
			name:        "cat with input",
			input:       "test input",
			command:     "cat",
			args:        []string{},
			wantSuccess: true,
			wantErr:     false,
		},
		{
			name:        "command not found with input",
			input:       "test",
			command:     "nonexistentcommand12345",
			args:        []string{},
			wantSuccess: false,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			executor := NewShellExecutor(&mockLogger{})
			result, err := executor.ExecuteWithInput(context.Background(), tt.input, tt.command, tt.args...)

			if (err != nil) != tt.wantErr {
				t.Errorf("ExecuteWithInput() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if result == nil {
				t.Error("ExecuteWithInput() result is nil")
				return
			}

			if result.Success != tt.wantSuccess {
				t.Errorf("ExecuteWithInput() success = %v, want %v", result.Success, tt.wantSuccess)
			}

			if tt.wantSuccess && tt.name == "cat with input" {
				if result.Stdout != tt.input {
					t.Errorf("ExecuteWithInput() stdout = %q, want %q", result.Stdout, tt.input)
				}
			}
		})
	}
}

func TestShellExecutor_ExecutionResult(t *testing.T) {
	executor := NewShellExecutor(&mockLogger{})

	// Test successful command with output
	result, err := executor.Execute(context.Background(), "echo", "test output")
	if err != nil {
		t.Fatalf("Execute() unexpected error: %v", err)
	}

	if result.Stdout == "" {
		t.Error("Execute() stdout is empty, expected output")
	}

	if result.ExitCode != 0 {
		t.Errorf("Execute() exit code = %d, want 0", result.ExitCode)
	}

	if !result.Success {
		t.Error("Execute() success = false, want true")
	}
}

func TestShellExecutor_ContextCancellation(t *testing.T) {
	executor := NewShellExecutor(&mockLogger{})
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	// Command should fail due to cancelled context
	_, err := executor.Execute(ctx, "sleep", "10")
	if err == nil {
		t.Error("Execute() with cancelled context should return error")
	}
}

func TestShellExecutor_ErrorIncludesStderr(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires sh")
	}

	tests := []struct {
		name   string
		script string
		suffix string
	}{
		{name: "stderr", script: "echo reason >&2; exit 3", suffix: "exit status 3: reason"},
		{name: "no stderr", script: "exit 3", suffix: "exit status 3"},
		{
			name:   "last ten lines",
			script: "for i in 1 2 3 4 5 6 7 8 9 10 11 12; do echo line$i >&2; done; exit 3",
			suffix: "exit status 3: line3\nline4\nline5\nline6\nline7\nline8\nline9\nline10\nline11\nline12",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			executor := NewShellExecutor(&mockLogger{})
			check := func(prefix string, result *output.ExecutionResult, err error) {
				t.Helper()
				var exitErr *exec.ExitError
				if !errors.As(err, &exitErr) {
					t.Fatalf("error = %v, want *exec.ExitError", err)
				}
				if want := prefix + tt.suffix; err.Error() != want {
					t.Errorf("error = %q, want %q", err.Error(), want)
				}
				if result == nil || result.ExitCode != 3 {
					t.Errorf("result = %#v, want exit code 3", result)
				}
			}

			result, err := executor.Execute(context.Background(), "sh", "-c", tt.script)
			check("command execution failed: ", result, err)
			result, err = executor.ExecuteWithInput(context.Background(), "", "sh", "-c", tt.script)
			check("command execution with input failed: ", result, err)
		})
	}
}

// getFalseCommand returns the appropriate false command for the OS.
func getFalseCommand() string {
	if runtime.GOOS == "windows" {
		return "cmd"
	}
	return "false"
}
