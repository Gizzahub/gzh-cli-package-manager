package output

import "context"

// EnvironmentType represents the type of detected environment.
type EnvironmentType string

const (
	// EnvNormal represents a normal environment without special handling.
	EnvNormal EnvironmentType = "normal"

	// EnvConda represents a conda/mamba environment.
	EnvConda EnvironmentType = "conda"

	// EnvVirtualenv represents a Python virtualenv.
	EnvVirtualenv EnvironmentType = "virtualenv"

	// EnvDocker represents execution inside a Docker container.
	EnvDocker EnvironmentType = "docker"

	// EnvWSL represents Windows Subsystem for Linux.
	EnvWSL EnvironmentType = "wsl"
)

// Environment contains information about the detected environment.
type Environment struct {
	// Type is the primary environment type.
	Type EnvironmentType

	// Name is the name of the environment (e.g., conda env name).
	Name string

	// Path is the path to the environment (e.g., virtualenv path).
	Path string

	// IsPipSafe indicates whether pip operations are safe.
	// For example, pip in conda environments may cause conflicts.
	IsPipSafe bool

	// Warnings contains any warnings about the environment.
	Warnings []string
}

// EnvironmentDetector reports the environment that updates run in.
type EnvironmentDetector interface {
	// Detect returns the current environment and never nil.
	Detect(ctx context.Context) *Environment
}
