package command

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/gizzahub/gzh-cli-core/cli"
)

// rootCmd represents the base command when called without any subcommands.
var rootCmd = &cobra.Command{
	Use:   "gz-pm",
	Short: "Package Manager Control - Unified package manager orchestration",
	Long: `gz-pm (Package Manager Control) is a CLI tool that orchestrates multiple
package managers (Homebrew, asdf, npm, pip, etc.) through a unified interface.

It provides a single, consistent interface to manage all your package managers,
making it easy to update, configure, and maintain your development environment.`,
	// Uncomment the following line if your bare application
	// has an action associated with it:
	// Run: func(cmd *cobra.Command, args []string) { },
}

// Execute runs the standalone application.
func Execute() { ExecuteWithDiagnostics(nil) }

// ExecuteWithDiagnostics connects CLI diagnostics to the injected application logger.
func ExecuteWithDiagnostics(configure func(quiet, verbose, debug bool)) {
	if err := standalone(configure).Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// NewRootCmd returns a fresh standalone tree.
func NewRootCmd() *cobra.Command { return standalone(nil) }

func standalone(configure func(bool, bool, bool)) *cobra.Command {
	root := NewEmbeddedCmd()
	var diagnostics cli.GlobalFlags
	cli.AddGlobalV2Flags(root, &diagnostics)
	if configure != nil {
		root.PersistentPreRun = func(_ *cobra.Command, _ []string) {
			configure(diagnostics.Quiet, diagnostics.Verbose, diagnostics.Debug)
		}
	}
	return root
}

// Definitions contain only help and callbacks. Each invocation owns its Cobra
// parents, writers, local flag sets and output selection.
func instantiate(def *cobra.Command) *cobra.Command {
	return &cobra.Command{Use: def.Use, Short: def.Short, Long: def.Long, RunE: def.RunE, Args: def.Args}
}

// NewEmbeddedCmd inherits diagnostics from its parent.
func NewEmbeddedCmd() *cobra.Command {
	root := instantiate(rootCmd)
	cli.DeclareTextOutput(root)
	registerVersion(root)
	registerUpdate(root)
	registerStatus(root)
	registerBootstrap(root)
	registerCleanup(root)
	registerManagers(root)
	return root
}
