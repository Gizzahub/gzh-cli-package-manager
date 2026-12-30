package command

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/gizzahub/gzh-cli-core/cli"
)

// Resolve before the use case. Package manager documents support text and JSON.
func addDocument(cmd *cobra.Command, format *string) {
	var flags cli.OutputV2Flags
	cli.AddOutputV2Flags(cmd, &flags)
	cmd.Long = strings.Replace(cmd.Long, "text, yaml, or JSON", "text or JSON", 1)
	cmd.Flags().Lookup("output").Usage = "Output format (text, json)"
	validate := cmd.Args
	*format = outputFormatText
	cmd.Args = func(cmd *cobra.Command, args []string) error {
		if err := validate(cmd, args); err != nil {
			return err
		}
		opts, err := flags.Resolve()
		if err != nil {
			return fmt.Errorf("resolve output: %w", err)
		}
		if opts.Format == "yaml" {
			return fmt.Errorf("unknown output format %q (supported: text, json)", opts.Format)
		}
		*format = opts.Format
		if opts.Compact {
			cmd.SetOut(compactWriter{cmd.OutOrStdout()})
		}
		return nil
	}
}

type compactWriter struct{ io.Writer }

func writeDocument(out io.Writer, data any) error {
	_, compact := out.(compactWriter)
	if err := cli.NewOutput().SetWriter(out).SetOptions(cli.OutputOptions{Format: outputFormatJSON, Compact: compact}).Print(data); err != nil {
		return fmt.Errorf("write JSON: %w", err)
	}
	return nil
}
