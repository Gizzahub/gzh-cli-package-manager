package manager

import "github.com/gizzahub/gzh-cli-package-manager/pkg/application/port/output"

// ValidateToolSelection distinguishes an omitted selection from an empty allowlist.
func ValidateToolSelection(tools []string) error {
	return output.ValidateToolSelection(tools) //nolint:wrapcheck // Same function under its earlier name.
}
