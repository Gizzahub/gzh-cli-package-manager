package command

import (
	"fmt"
	"os"
	"sync"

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

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	if err := NewRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// NewRootCmd returns the standalone command including global diagnostics.
func NewRootCmd() *cobra.Command {
	registerDiagnostics()
	return rootCmd
}

func init() { cli.DeclareTextOutput(rootCmd) }

// NewEmbeddedCmd uses the host command’s diagnostics.
func NewEmbeddedCmd() *cobra.Command { return rootCmd }

var registerDiagnostics = sync.OnceFunc(func() {
	var diagnostics cli.GlobalFlags
	cli.AddGlobalV2Flags(rootCmd, &diagnostics)
})
