// Package version provides shared version comparison utilities for adapters.
package version

import "github.com/gizzahub/gzh-cli-package-manager/pkg/domain/manager"

// DetermineUpdateType compares two version strings and returns the update type.
// The rule is manager.DetermineUpdateType of the domain layer.
func DetermineUpdateType(current, latest string) manager.UpdateType {
	return manager.DetermineUpdateType(current, latest)
}
