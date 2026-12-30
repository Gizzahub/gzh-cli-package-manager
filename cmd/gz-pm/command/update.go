package command

import (
	"context"
	"fmt"
	"maps"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/gizzahub/gzh-cli-package-manager/pkg/application/dto"
	"github.com/gizzahub/gzh-cli-package-manager/pkg/application/port/input"
	"github.com/gizzahub/gzh-cli-package-manager/pkg/domain/manager"
)

var (
	updateAll             bool
	updateDryRun          bool
	updateManagers        string
	updateGroup           string
	updateStrategy        string
	updateOutput          string
	updatePipAllowConda   bool
	updateBump            bool
	updateMiseDir         string
	updateMiseLocal       bool
	updateMiseTools       []string
	updateConfigPath      string
	updateUseCase         input.UpdateUseCase
	updateCheckDuplicates bool
	updateBounded         bool
	updateBatchSize       int
	updateStateFile       string
	updateMaxDuration     time.Duration
	updateMinFreeGiB      uint64
	updateMaxSwapGiB      uint64
)

// SetUpdateUseCase injects the update use case dependency.
func SetUpdateUseCase(uc input.UpdateUseCase) {
	updateUseCase = uc
}

// updateCmd represents the update command.
var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update package managers and packages",
	Long: `Update package managers and their packages.

Examples:
  # Update all package managers
  gz-pm update --all

  # Preview changes without executing
  gz-pm update --all --dry-run

  # Update specific managers only
  gz-pm update --managers brew,asdf,npm

  # Update only the packages of a group from the preferences file
  gz-pm update --group ai

  # Use specific update strategy
  gz-pm update --all --strategy stable`,
	RunE: func(cmd *cobra.Command, _ []string) error {
		req, err := buildUpdateRequest(cmd)
		if err != nil {
			return err
		}
		if updateUseCase == nil {
			return fmt.Errorf("update use case not initialized")
		}

		var duplicates any
		if updateCheckDuplicates {
			duplicates = writeUpdateDuplicateReport(cmd, req.Disabled)
		}

		ctx := cmd.Context()

		// Execute update
		resp, err := updateUseCase.Update(ctx, req)
		if err != nil {
			return fmt.Errorf("update managers: %w", err)
		}

		// Display results
		switch updateOutput {
		case outputFormatJSON:
			var document any = resp
			if updateCheckDuplicates {
				document = map[string]any{"update": resp, "duplicates": duplicates}
			}
			if err := writeDocument(cmd.OutOrStdout(), document); err != nil {
				return err
			}
		case outputFormatText:
			displayUpdateText(resp)
		default:
			return fmt.Errorf("unknown output format %q (supported: text, json)", updateOutput)
		}

		// Exit with appropriate code
		if resp.Summary.FailedManagers > 0 {
			if resp.Summary.SuccessfulManagers > 0 {
				os.Exit(1) // Partial failure
			} else {
				os.Exit(2) // Complete failure
			}
		}
		if resp.Deferred {
			os.Exit(3)
		}
		return nil
	},
}

func displayUpdateText(resp *dto.UpdateResponse) {
	if resp.DryRun {
		fmt.Println("🧪 Package Manager Update (DRY-RUN)")
	} else {
		fmt.Println("📦 Package Manager Update")
	}
	fmt.Println()

	// Display individual manager results
	for _, result := range resp.Results {
		statusIcon := "✅"
		if result.Skipped {
			statusIcon = "⚠️"
		} else if !result.Success {
			statusIcon = "❌"
		}

		fmt.Printf("%s %s\n", statusIcon, result.Name)
		switch {
		case result.Skipped:
			fmt.Printf("   Skipped: %s\n", result.SkipReason)
		case result.Success:
			displaySuccessfulUpdate(result)
		default:
			fmt.Printf("   Error: %s\n", indentLines(result.Error))
		}
		fmt.Println()
	}

	displayUpdateSummary(resp.Summary)
}

func displaySuccessfulUpdate(result *dto.ManagerUpdateResult) {
	fmt.Printf("   Duration: %.1fs\n", result.Duration)
	if result.Message != "" {
		fmt.Printf("   %s\n", indentLines(result.Message))
	}
	if len(result.UpdatedPackages) > 0 {
		fmt.Printf("   Updated: %d packages\n", len(result.UpdatedPackages))
		for i := range result.UpdatedPackages {
			fmt.Printf("      • %s\n", result.UpdatedPackages[i].Name)
		}
	} else if result.Message == "" {
		fmt.Println("   No packages updated")
	}
	if result.SpaceFreed > 0 {
		fmt.Printf("   Space freed: %.1f MB\n", float64(result.SpaceFreed)/(1024*1024))
	}
}

// indentLines keeps continuation lines aligned with the manager they belong to.
func indentLines(text string) string {
	return strings.ReplaceAll(text, "\n", "\n   ")
}

// displayUpdateSummary prints the aggregate update results.
func displayUpdateSummary(summary *dto.UpdateSummary) {
	fmt.Println("📊 Summary")
	fmt.Printf("   Total Managers: %d\n", summary.TotalManagers)
	fmt.Printf("   Successful: %d\n", summary.SuccessfulManagers)
	fmt.Printf("   Failed: %d\n", summary.FailedManagers)
	if summary.SkippedManagers > 0 {
		fmt.Printf("   Skipped: %d\n", summary.SkippedManagers)
	}
	fmt.Printf("   Total Packages Updated: %d\n", summary.TotalPackagesUpdated)
	if summary.TotalBytesDownloaded > 0 {
		fmt.Printf("   Total Downloaded: %.1f MB\n", float64(summary.TotalBytesDownloaded)/(1024*1024))
	}
	if summary.TotalSpaceFreed > 0 {
		fmt.Printf("   Total Space Freed: %.1f MB\n", float64(summary.TotalSpaceFreed)/(1024*1024))
	}
	fmt.Printf("   Total Duration: %.1fs\n", summary.TotalDuration)
}

// writeUpdateDuplicateReport prints the status duplicates report.
// A warning, a note, or a collection failure is written to the command
// error stream and does not stop the update. Managers that the update leaves
// out as disabled are not queried.
func writeUpdateDuplicateReport(cmd *cobra.Command, disabled []manager.ManagerID) any {
	home, search, err := currentDuplicateEnvironment()
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "duplicate report: %v\n", err)
		return nil
	}
	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}
	adapters := maps.Clone(managerAdapters)
	for _, id := range disabled {
		delete(adapters, id)
	}
	findings, err := collectDuplicateFindings(ctx, adapters, home, search)
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "duplicate report: %v\n", err)
		return nil
	}
	if updateOutput == outputFormatJSON {
		return findings
	}
	if err := writeDuplicateReport(cmd.OutOrStdout(), updateOutput, findings); err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "duplicate report: %v\n", err)
	}
	return findings
}

func registerUpdate(root *cobra.Command) {
	updateNode := instantiate(updateCmd)

	root.AddCommand(updateNode)

	// Flags
	updateNode.Flags().BoolVarP(&updateAll, "all", "a", false, "Update all package managers except those disabled in the preferences file")
	updateNode.Flags().BoolVar(&updateDryRun, "dry-run", false, "Preview changes without executing")
	updateNode.Flags().StringVarP(&updateManagers, "managers", "m", "", "Comma-separated list of managers to update")
	updateNode.Flags().StringVarP(&updateGroup, "group", "g", "", "Update only the packages of this group from the preferences file")
	updateNode.Flags().StringVar(&updateStrategy, "strategy", "stable", "Update strategy (latest|stable|minor|micro|fixed); minor/micro require mise")
	updateNode.Flags().BoolVar(&updateBump, "bump", false, "Allow mise to rewrite version requests (requires --managers mise)")
	updateNode.Flags().StringVar(&updateMiseDir, "mise-dir", "", "Load mise configuration from this directory (default: current directory)")
	updateNode.Flags().BoolVar(&updateMiseLocal, "mise-local", false, "Restrict mise updates to project-local configuration")
	updateNode.Flags().StringSliceVar(&updateMiseTools, "mise-tools", nil, "Comma-separated declared mise tools to update (default: all active tools)")
	updateNode.Flags().StringVar(&updateConfigPath, "config", "", "Update preferences YAML (default: $XDG_CONFIG_HOME/gz-pm/config.yaml)")
	addDocument(updateNode, &updateOutput)
	updateNode.Flags().BoolVar(&updatePipAllowConda, "pip-allow-conda", false, "Allow pip updates in conda environments")
	updateNode.Flags().BoolVar(&updateCheckDuplicates, "check-duplicates", false, "Print the status duplicates report without failing the update")
	updateNode.Flags().BoolVar(&updateBounded, "bounded", false, "Run selected mise and brew packages sequentially with resource checks")
	updateNode.Flags().IntVar(&updateBatchSize, "batch-size", 3, "Maximum selected packages to start in one bounded run")
	updateNode.Flags().StringVar(&updateStateFile, "state-file", "", "State file required by --bounded for resume")
	updateNode.Flags().DurationVar(&updateMaxDuration, "max-duration", 0, "Stop starting bounded packages after this duration (0 disables limit)")
	updateNode.Flags().Uint64Var(&updateMinFreeGiB, "min-free-gib", 0, "Defer bounded work below this free disk threshold")
	updateNode.Flags().Uint64Var(&updateMaxSwapGiB, "max-swap-gib", 0, "Defer bounded work above this macOS swap threshold")
}
