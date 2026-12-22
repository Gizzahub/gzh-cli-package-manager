package output

import (
	"context"

	"github.com/gizzahub/gzh-cli-package-manager/pkg/domain/manager"
)

// ManagerAdapter is the port to one native package manager.
// The infrastructure layer implements it for Homebrew, asdf, npm and others.
type ManagerAdapter interface {
	// Detect checks if the package manager is installed on the system.
	Detect(ctx context.Context) (bool, error)

	// GetVersion retrieves the version of the installed package manager.
	GetVersion(ctx context.Context) (string, error)

	// GetBinaryPath returns the path to the package manager binary.
	GetBinaryPath(ctx context.Context) (string, error)

	// GetConfigPath returns the path to the package manager configuration.
	GetConfigPath(ctx context.Context) (string, error)

	// ListPackages retrieves all packages managed by this manager.
	ListPackages(ctx context.Context) ([]manager.Package, error)

	// CheckHealth performs best-effort health checks on the package manager.
	// Probe failures are reported as StatusDegraded with a nil error; callers
	// should use the returned status, rather than error, for health state.
	CheckHealth(ctx context.Context) (manager.Status, error)

	// Update performs update operations on the package manager and its packages.
	Update(ctx context.Context, opts UpdateOptions) (*UpdateResult, error)
}

// UpdateOptions contains options for updating packages.
type UpdateOptions struct {
	// Bump permits mise to rewrite version requests explicitly.
	Bump bool

	// MiseDir and MiseLocal select the mise configuration scope.
	MiseDir   string
	MiseLocal bool
	// DryRun performs a dry run without actually updating.
	DryRun bool

	// Packages lists specific packages to update.
	// If empty, all packages are updated.
	Packages []string

	// Strategy specifies the update strategy.
	Strategy UpdateStrategy
}

// UpdateStrategy defines how packages should be updated.
type UpdateStrategy string

const (
	// StrategyLatest updates to the latest version (including pre-releases).
	StrategyLatest UpdateStrategy = "latest"

	// StrategyStable updates to the latest stable version only.
	StrategyStable UpdateStrategy = "stable"

	// StrategyMinor updates to the latest minor version (no major updates).
	StrategyMinor UpdateStrategy = "minor"

	// StrategyMicro permits patch updates only.
	StrategyMicro UpdateStrategy = "micro"

	// StrategyFixed does not update, only shows available updates.
	StrategyFixed UpdateStrategy = "fixed"
)

// UpdateResult contains the result of an update operation.
type UpdateResult struct {
	// Success indicates if the update succeeded.
	Success bool

	// UpdatedPackages lists packages that were updated.
	UpdatedPackages []string

	// FailedPackages lists packages that failed to update.
	FailedPackages []string

	// Message contains a human-readable status message.
	Message string
}
