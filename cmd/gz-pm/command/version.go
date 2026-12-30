package command

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/gizzahub/gzh-cli-package-manager/internal/version"
)

// versionCmd represents the version command.
var (
	versionOutput string
	versionCmd    = &cobra.Command{
		Use:   "version",
		Short: "Display version information",
		Long: `Display version information including the semantic version,
git commit hash, build date, Go version, and platform.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			info := version.Get()
			if versionOutput == outputFormatJSON {
				return writeDocument(cmd.OutOrStdout(), info)
			}
			fmt.Println(info.String())
			return nil
		},
	}
)

func init() {
	addDocument(versionCmd, &versionOutput)
	rootCmd.AddCommand(versionCmd)
}
