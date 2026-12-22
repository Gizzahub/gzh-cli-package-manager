package manager

import (
	"context"

	"github.com/gizzahub/gzh-cli-package-manager/pkg/application/port/output"
	"github.com/gizzahub/gzh-cli-package-manager/pkg/domain/manager"
)

// The update port belongs to the application layer. These names keep existing
// importers of this package compiling; each is the same type or value.
type (
	// Adapter is the port that each package manager adapter implements.
	Adapter = output.ManagerAdapter
	// UpdateOptions contains options for updating packages.
	UpdateOptions = output.UpdateOptions
	// UpdateStrategy defines how packages should be updated.
	UpdateStrategy = output.UpdateStrategy
	// UpdateResult contains the result of an update operation.
	UpdateResult = output.UpdateResult
)

// Update strategies of the application port.
const (
	StrategyLatest = output.StrategyLatest
	StrategyStable = output.StrategyStable
	StrategyMinor  = output.StrategyMinor
	StrategyMicro  = output.StrategyMicro
	StrategyFixed  = output.StrategyFixed
)

// Searcher is an optional capability for managers that support package search.
// Winget, Scoop, and Chocolatey implement this interface for per-manager CLI.
type Searcher interface {
	// Search finds packages matching query in the manager's sources/catalog.
	Search(ctx context.Context, query string) ([]manager.Package, error)
}

// Installer is an optional capability for install/uninstall operations.
// Winget, Scoop, and Chocolatey implement this for per-manager CLI.
type Installer interface {
	// Install installs a package by ID/name. When dryRun is true, no native
	// install is executed; the adapter reports what would run.
	Install(ctx context.Context, pkgID string, dryRun bool) error

	// Uninstall removes a package by ID/name. When dryRun is true, no native
	// uninstall is executed.
	Uninstall(ctx context.Context, pkgID string, dryRun bool) error
}

// Source describes a package source (e.g. winget catalog / msstore).
type Source struct {
	// Name is the source identifier (e.g. "winget", "msstore").
	Name string
	// Arg is the source argument/URL when available.
	Arg string
}

// SourceLister is an optional capability for managers that expose package sources.
type SourceLister interface {
	// ListSources returns configured package sources.
	ListSources(ctx context.Context) ([]Source, error)
}

// Bucket describes a Scoop bucket.
type Bucket struct {
	// Name is the bucket name (e.g. "main", "extras").
	Name string
	// Source is the remote URL or path when available.
	Source string
}

// BucketManager is an optional capability for Scoop-style bucket operations.
type BucketManager interface {
	// ListBuckets returns configured buckets.
	ListBuckets(ctx context.Context) ([]Bucket, error)
	// AddBucket adds a bucket by name (and optional URL).
	AddBucket(ctx context.Context, name, url string) error
	// RemoveBucket removes a bucket by name.
	RemoveBucket(ctx context.Context, name string) error
}
