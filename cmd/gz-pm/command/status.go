package command

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/gizzahub/gzh-cli-package-manager/pkg/application/dto"
	"github.com/gizzahub/gzh-cli-package-manager/pkg/application/port/input"
)

var (
	statusVerbose bool
	statusOutput  string
	statusUseCase input.StatusUseCase
)

const statusPackageDisplayLimit = 10

// SetStatusUseCase injects the status use case dependency.
func SetStatusUseCase(uc input.StatusUseCase) {
	statusUseCase = uc
}

// statusCmd represents the status command.
var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Display package manager status",
	Long: `Display the status of all package managers on the system.

Shows which managers are installed, their versions, and package counts.

Use --details to display:
  - First 10 packages from each installed manager
  - Update indicators (⬆️) for packages with available updates
  - Version transitions showing current → available versions

Example:
  gz-pm status           # Show summary only
  gz-pm status --details # Show packages and details`,
	RunE: func(cmd *cobra.Command, _ []string) error {
		if statusOutput != outputFormatText && statusOutput != outputFormatJSON {
			return fmt.Errorf("unknown output format %q (supported: text, json)", statusOutput)
		}
		if statusUseCase == nil {
			return fmt.Errorf("status use case not initialized")
		}

		ctx := context.Background()
		req := &dto.StatusRequest{
			Verbose: statusVerbose,
			Refresh: false,
		}

		resp, err := statusUseCase.GetStatus(ctx, req)
		if err != nil {
			return fmt.Errorf("get status: %w", err)
		}

		// Handle output format
		switch statusOutput {
		case outputFormatJSON:
			if err := writeDocument(cmd.OutOrStdout(), resp); err != nil {
				return err
			}
		case outputFormatText:
			displayText(resp)
		default:
			return fmt.Errorf("unknown output format %q (supported: text, json)", statusOutput)
		}
		return nil
	},
}

func displayText(resp *dto.StatusResponse) {
	fmt.Println("📋 Package Manager Status")
	fmt.Println()

	for _, mgr := range resp.Managers {
		displayManagerText(mgr, statusVerbose)
		fmt.Println()
	}

	displaySummaryText(resp.Summary)
}

func displayManagerText(mgr *dto.ManagerStatus, verbose bool) {
	if !mgr.Installed {
		fmt.Printf("⛔ %s (%s)\n", mgr.Name, mgr.Type)
		return
	}

	fmt.Printf("✅ %s (%s)\n", mgr.Name, mgr.Type)
	fmt.Printf("   Version: %s\n", mgr.Version)
	fmt.Printf("   Status: %s\n", mgr.Status)
	fmt.Printf("   Packages: %d (Updates: %d)\n", mgr.PackageCount, mgr.UpdatableCount)
	displayPackagesText(mgr.Packages, verbose)
}

func displayPackagesText(packages []dto.PackageInfo, verbose bool) {
	if !verbose || len(packages) == 0 {
		return
	}

	fmt.Println("   ")
	limit := min(len(packages), statusPackageDisplayLimit)
	for i := range limit {
		displayPackageText(&packages[i])
	}
	if len(packages) > statusPackageDisplayLimit {
		fmt.Printf("   ... and %d more packages\n", len(packages)-statusPackageDisplayLimit)
	}
}

func displayPackageText(pkg *dto.PackageInfo) {
	updateIcon := "  "
	if pkg.UpdateType != "" && pkg.UpdateType != "none" {
		updateIcon = "⬆️ "
	}

	fmt.Printf("   %s %s %s", updateIcon, pkg.Name, pkg.CurrentVersion)
	if pkg.AvailableVersion != "" {
		fmt.Printf(" → %s", pkg.AvailableVersion)
	}
	fmt.Println()
}

func displaySummaryText(summary *dto.StatusSummary) {
	fmt.Println("📊 Summary")
	fmt.Printf("   Total Managers: %d\n", summary.TotalManagers)
	fmt.Printf("   Installed: %d\n", summary.InstalledManagers)
	fmt.Printf("   Healthy: %d\n", summary.HealthyManagers)
	fmt.Printf("   Total Packages: %d\n", summary.TotalPackages)
	fmt.Printf("   Updates Available: %d\n", summary.UpdatablePackages)
}

func registerStatus(root *cobra.Command) {
	statusNode := instantiate(statusCmd)
	statusNode.AddCommand(newDuplicatesCmd())

	root.AddCommand(statusNode)

	// Flags
	statusNode.Flags().BoolVar(&statusVerbose, "details", false, "Show detailed status information")
	addDocument(statusNode, &statusOutput)
}
