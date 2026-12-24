package command

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/gizzahub/gzh-cli-package-manager/pkg/application/dto"
	"github.com/gizzahub/gzh-cli-package-manager/pkg/domain/manager"
	"github.com/gizzahub/gzh-cli-package-manager/pkg/infrastructure/config"
)

func buildUpdateRequest(cmd *cobra.Command) (*dto.UpdateRequest, error) {
	if err := validateUpdateFlags(cmd); err != nil {
		return nil, err
	}
	cfg, err := loadUpdateConfig(cmd)
	if err != nil {
		return nil, fmt.Errorf("load update preferences: %w", err)
	}
	policy := resolveUpdatePolicy(cmd, cfg.Resolve(""))
	if validationErr := dto.ValidateUpdateStrategy(policy.Strategy); validationErr != nil {
		return nil, fmt.Errorf("validate update flags: %w", validationErr)
	}
	req := &dto.UpdateRequest{
		All:             updateAll,
		DryRun:          updateDryRun,
		Strategy:        policy.Strategy,
		Bump:            policy.Bump,
		MiseDir:         policy.MiseDir,
		MiseLocal:       policy.MiseLocal,
		MiseTools:       policy.MiseTools,
		PipAllowConda:   updatePipAllowConda,
		CheckDuplicates: updateCheckDuplicates,
		Bounded: dto.BoundedUpdateOptions{
			Enabled: updateBounded, BatchSize: updateBatchSize, StateFile: updateStateFile,
			MaxDuration: updateMaxDuration, MinFreeGiB: updateMinFreeGiB, MaxSwapGiB: updateMaxSwapGiB,
		},
		Policies: make(map[manager.ManagerID]dto.UpdatePolicy, len(cfg.Managers)),
	}
	group, err := selectUpdateManagers(req, cfg)
	if err != nil {
		return nil, err
	}
	if policy.Bump && (req.All || len(req.ManagerIDs) != 1 || req.ManagerIDs[0] != manager.ManagerMise) {
		return nil, fmt.Errorf("--bump requires --managers mise; configure managers.mise.bump for --all")
	}
	for id := range cfg.Managers {
		req.Policies[id] = resolveManagerPolicy(cmd, cfg, id)
	}
	for id, packages := range group {
		override := resolveManagerPolicy(cmd, cfg, id)
		if id == manager.ManagerMise {
			override.MiseTools = packages
		} else {
			override.Packages = packages
		}
		req.Policies[id] = override
	}
	return req, nil
}

// selectUpdateManagers fills in which managers run and returns the selected group.
func selectUpdateManagers(req *dto.UpdateRequest, cfg *config.UpdateConfig) (config.Group, error) {
	if req.All {
		req.Disabled = cfg.Disabled()
	}
	if updateGroup != "" {
		group, err := cfg.Group(updateGroup)
		if err != nil {
			return nil, fmt.Errorf("select update group: %w", err)
		}
		req.Group = updateGroup
		req.ManagerIDs = slices.Sorted(maps.Keys(group))
		return group, nil
	}
	ids, err := parseUpdateManagers(updateManagers)
	if err != nil {
		return nil, err
	}
	req.ManagerIDs = ids
	if !req.All && len(ids) == 0 {
		return nil, fmt.Errorf("one of --all, --managers or --group is required")
	}
	return nil, nil
}

func resolveManagerPolicy(cmd *cobra.Command, cfg *config.UpdateConfig, id manager.ManagerID) dto.UpdatePolicy {
	policy := resolveUpdatePolicy(cmd, cfg.Resolve(id))
	if id != manager.ManagerMise {
		policy.MiseDir, policy.MiseLocal = "", false
		policy.MiseTools = nil
	}
	return policy
}

func validateUpdateFlags(cmd *cobra.Command) error {
	if err := validateGroupFlag(cmd); err != nil {
		return err
	}
	if cmd.Flags().Changed("mise-tools") && len(updateMiseTools) == 0 {
		return fmt.Errorf("--mise-tools must select at least one declared tool")
	}
	if updateOutput != outputFormatText && updateOutput != outputFormatJSON {
		return fmt.Errorf("unknown output format %q (supported: text, json)", updateOutput)
	}
	if updateBounded {
		if updateBatchSize < 1 || updateBatchSize > 3 {
			return fmt.Errorf("--batch-size must be between 1 and 3 in bounded mode")
		}
		if updateStateFile == "" {
			return fmt.Errorf("--bounded requires --state-file")
		}
		if updateMaxDuration < 0 {
			return fmt.Errorf("--max-duration must not be negative")
		}
	}
	return nil
}

func validateGroupFlag(cmd *cobra.Command) error {
	if !cmd.Flags().Changed("group") {
		return nil
	}
	if updateGroup == "" {
		return fmt.Errorf("--group must name a group")
	}
	if updateAll || updateManagers != "" || updateBounded || cmd.Flags().Changed("mise-tools") {
		return fmt.Errorf("--group cannot be combined with --all, --managers, --mise-tools or --bounded")
	}
	return nil
}

func loadUpdateConfig(cmd *cobra.Command) (*config.UpdateConfig, error) {
	path := updateConfigPath
	if path == "" {
		var err error
		path, err = config.DefaultPath()
		if err != nil {
			return nil, fmt.Errorf("resolve update config: %w", err)
		}
	}
	cfg, err := config.Load(path, cmd.Flags().Changed("config"))
	if err != nil {
		return nil, fmt.Errorf("load update config: %w", err)
	}
	return cfg, nil
}

func parseUpdateManagers(value string) ([]manager.ManagerID, error) {
	if value == "" {
		return nil, nil
	}
	ids := make([]manager.ManagerID, 0)
	for _, part := range strings.Split(value, ",") {
		id := strings.TrimSpace(part)
		if id == "" {
			return nil, fmt.Errorf("manager list contains an empty name")
		}
		ids = append(ids, manager.ManagerID(id))
	}
	return ids, nil
}

//nolint:gocritic // Value copy keeps the caller's persisted policy immutable.
func resolveUpdatePolicy(cmd *cobra.Command, policy dto.UpdatePolicy) dto.UpdatePolicy {
	if cmd.Flags().Changed("strategy") {
		policy.Strategy = dto.UpdateStrategy(updateStrategy)
	}
	if cmd.Flags().Changed("bump") {
		policy.Bump = updateBump
	}
	if cmd.Flags().Changed("mise-dir") {
		policy.MiseDir = updateMiseDir
	}
	if cmd.Flags().Changed("mise-local") {
		policy.MiseLocal = updateMiseLocal
	}
	if cmd.Flags().Changed("mise-tools") {
		policy.MiseTools = updateMiseTools
	}
	return policy
}
