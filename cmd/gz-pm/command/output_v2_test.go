package command

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/gizzahub/gzh-cli-core/cli"
)

func TestCLIOutputPolicy(t *testing.T) {
	root := NewRootCmd()
	cli.DeclareCobraBuiltins(root)
	if err := cli.ValidateOutputTree(root); err != nil {
		t.Fatal(err)
	}
	missing := &cobra.Command{Use: "unclassified-output", Hidden: true}
	root.AddCommand(missing)
	defer root.RemoveCommand(missing)
	if cli.ValidateOutputTree(root) == nil {
		t.Fatal("unclassified hidden command accepted")
	}
}

func TestIndependentOutputSelections(t *testing.T) {
	for _, args := range [][]string{{"--llm"}, {"--json"}, {"-o", "text"}, {"-o", "json"}} {
		root := NewRootCmd()
		var out bytes.Buffer
		root.SetOut(&out)
		root.SetArgs(append([]string{"version"}, args...))
		if err := root.Execute(); err != nil {
			t.Fatal(err)
		}
		if args[len(args)-1] != "text" && (!json.Valid(out.Bytes()) || (strings.Count(out.String(), "\n") == 1) != (args[0] == "--llm")) {
			t.Fatalf("%v: %q", args, out.String())
		}
	}
}
