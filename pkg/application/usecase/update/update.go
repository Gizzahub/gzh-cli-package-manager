// Package update implements the update use case for updating package managers.
// It orchestrates fetching managers, executing updates, and collecting results.
package update

import (
	"context"
	"fmt"
	"time"

	"github.com/gizzahub/gzh-cli-package-manager/pkg/application/dto"
	"github.com/gizzahub/gzh-cli-package-manager/pkg/application/port/output"
	"github.com/gizzahub/gzh-cli-package-manager/pkg/domain/manager"
)

const (
	managerIDFieldKey = "manager_id"
	managerFieldKey   = "manager"
)

// UseCase implements the update use case.
type UseCase struct {
	managerRepo manager.Repository
	logger      output.Logger
	adapters    map[manager.ManagerID]output.ManagerAdapter
	envDetector output.EnvironmentDetector
}

// NewUseCase creates a new update use case. A nil envDetector interface turns
// environment detection off.
func NewUseCase(
	managerRepo manager.Repository,
	logger output.Logger,
	adapters map[manager.ManagerID]output.ManagerAdapter,
	envDetector output.EnvironmentDetector,
) *UseCase {
	return &UseCase{
		managerRepo: managerRepo,
		logger:      logger,
		adapters:    adapters,
		envDetector: envDetector,
	}
}

// Update performs update operations on package managers.
func (uc *UseCase) Update(ctx context.Context, req *dto.UpdateRequest) (*dto.UpdateResponse, error) {
	startTime := time.Now()
	if err := validateRequest(req); err != nil {
		return nil, err
	}

	uc.logger.Info(
		ctx, "Starting package manager update",
		output.Field{Key: "all", Value: req.All},
		output.Field{Key: "dry_run", Value: req.DryRun},
		output.Field{Key: "strategy", Value: string(req.Strategy)},
	)

	managers, err := uc.selectManagers(ctx, req)
	if err != nil {
		return nil, err
	}
	if err := uc.validatePolicies(managers, req); err != nil {
		return nil, err
	}
	if req.Bounded.Enabled {
		return uc.updateBounded(ctx, managers, req)
	}

	if len(managers) == 0 {
		uc.logger.Info(ctx, "No managers to update")
		return &dto.UpdateResponse{
			Results: []*dto.ManagerUpdateResult{},
			Summary: &dto.UpdateSummary{},
			DryRun:  req.DryRun,
		}, nil
	}

	// Detect environment for pip safety checks
	var env *output.Environment
	if uc.envDetector != nil {
		env = uc.envDetector.Detect(ctx)
		if len(env.Warnings) > 0 {
			for _, warning := range env.Warnings {
				uc.logger.Warn(ctx, warning)
			}
		}
	}

	// Update each manager
	results := make([]*dto.ManagerUpdateResult, 0, len(managers))
	summary := &dto.UpdateSummary{
		TotalManagers: len(managers),
	}

	for _, mgr := range managers {
		// Check if pip should be skipped in conda environment
		if shouldSkipPip(mgr.ID, env, req.PipAllowConda) {
			uc.logger.Warn(
				ctx, "Skipping pip update in conda environment",
				output.Field{Key: "env_type", Value: string(env.Type)},
				output.Field{Key: "env_name", Value: env.Name},
			)
			result := &dto.ManagerUpdateResult{
				ID:                 mgr.ID,
				Name:               mgr.Name,
				Success:            true, // Not a failure, intentional skip
				Skipped:            true,
				SkipReason:         fmt.Sprintf("Conda environment detected (%s). Use --pip-allow-conda to override.", env.Name),
				UpdatedPackages:    []dto.PackageUpdate{},
				SkippedPackages:    []string{},
				PackageCorrelation: dto.CorrelationNotApplicable,
			}
			results = append(results, result)
			summary.SkippedManagers++
			continue
		}

		uc.logger.Info(ctx, "Updating manager", output.Field{Key: managerFieldKey, Value: mgr.Name})

		result := uc.updateManager(ctx, mgr, uc.updateOptions(mgr.ID, req))
		results = append(results, result)

		// Update summary
		switch {
		case result.Skipped:
			summary.SkippedManagers++
		case result.Success:
			summary.SuccessfulManagers++
		default:
			summary.FailedManagers++
		}
		summary.TotalPackagesUpdated += len(result.UpdatedPackages)
		summary.TotalBytesDownloaded += result.BytesDownloaded
		summary.TotalSpaceFreed += result.SpaceFreed
	}

	summary.TotalDuration = time.Since(startTime).Seconds()

	uc.logger.Info(
		ctx, "Update completed",
		output.Field{Key: "successful", Value: summary.SuccessfulManagers},
		output.Field{Key: "failed", Value: summary.FailedManagers},
		output.Field{Key: "skipped", Value: summary.SkippedManagers},
		output.Field{Key: "packages_updated", Value: summary.TotalPackagesUpdated},
		output.Field{Key: "duration_seconds", Value: summary.TotalDuration},
	)

	return &dto.UpdateResponse{
		Results: results,
		Summary: summary,
		DryRun:  req.DryRun,
	}, nil
}

func shouldSkipPip(id manager.ManagerID, env *output.Environment, allowConda bool) bool {
	return id == manager.ManagerPip && env != nil && !env.IsPipSafe && !allowConda
}

func (uc *UseCase) selectManagers(ctx context.Context, req *dto.UpdateRequest) ([]*manager.Manager, error) {
	switch {
	case req.Group != "":
		return uc.selectGroup(ctx, req)
	case req.All:
		if len(req.Disabled) > 0 {
			uc.logger.Info(ctx, "Leaving out managers disabled in the preferences file", output.Field{Key: "managers", Value: req.Disabled})
		}
		managers, err := uc.managerRepo.FindInstalled(ctx, req.Disabled...)
		if err != nil {
			uc.logger.Error(ctx, "Failed to find installed managers", err)
			return nil, fmt.Errorf("failed to find installed managers: %w", err)
		}
		return managers, nil
	case len(req.ManagerIDs) > 0:
		managers := make([]*manager.Manager, 0, len(req.ManagerIDs))
		for _, id := range req.ManagerIDs {
			mgr, err := uc.managerRepo.FindByID(ctx, id)
			if err != nil {
				uc.logger.Error(ctx, "Failed to fetch manager", err, output.Field{Key: managerIDFieldKey, Value: id})
				return nil, fmt.Errorf("failed to fetch manager %s: %w", id, err)
			}
			if !mgr.Installed {
				uc.logger.Warn(ctx, "Manager not installed, skipping", output.Field{Key: managerIDFieldKey, Value: id})
				continue
			}
			managers = append(managers, mgr)
		}
		return managers, nil
	default:
		return nil, fmt.Errorf("either --all flag or --managers must be specified")
	}
}

// selectGroup only checks that each manager exists. The repository lookup would
// also list every package and run health checks, which a group does not need.
func (uc *UseCase) selectGroup(ctx context.Context, req *dto.UpdateRequest) ([]*manager.Manager, error) {
	managers := make([]*manager.Manager, 0, len(req.ManagerIDs))
	for _, id := range req.ManagerIDs {
		adapter, ok := uc.adapters[id]
		if !ok {
			return nil, fmt.Errorf("group %s: no adapter found for manager: %s", req.Group, id)
		}
		installed, err := adapter.Detect(ctx)
		if err != nil {
			return nil, fmt.Errorf("group %s: detect %s: %w", req.Group, id, err)
		}
		if !installed {
			uc.logger.Warn(ctx, "Manager not installed, skipping", output.Field{Key: managerIDFieldKey, Value: id})
			continue
		}
		managers = append(managers, &manager.Manager{ID: id, Name: string(id), Installed: true})
	}
	if len(managers) == 0 {
		return nil, fmt.Errorf("group %s: none of its managers is installed", req.Group)
	}
	return managers, nil
}

// updateManager updates a single manager.
func (uc *UseCase) updateManager(
	ctx context.Context,
	mgr *manager.Manager,
	opts output.UpdateOptions,
) *dto.ManagerUpdateResult {
	startTime := time.Now()

	result := &dto.ManagerUpdateResult{
		ID:                 mgr.ID,
		Name:               mgr.Name,
		UpdatedPackages:    []dto.PackageUpdate{},
		SkippedPackages:    []string{},
		MetadataPilot:      isMetadataPilot(mgr.ID),
		PackageCorrelation: dto.CorrelationNotApplicable,
	}

	// Get the adapter for this manager
	adapter, exists := uc.adapters[mgr.ID]
	if !exists {
		result.Success = false
		errMsg := fmt.Sprintf("no adapter found for manager: %s", mgr.ID)
		result.Error = errMsg
		uc.logger.Error(ctx, "No adapter found", fmt.Errorf("%s", errMsg), output.Field{Key: managerIDFieldKey, Value: mgr.ID})
		return result
	}

	snapshot := uc.preUpdateSnapshot(ctx, adapter, mgr, opts.DryRun)

	updateResult, err := adapter.Update(ctx, opts)
	if err != nil {
		result.Success = false
		result.Error = err.Error()
		uc.logger.Error(ctx, "Update failed", err, output.Field{Key: managerFieldKey, Value: mgr.Name})
		result.Duration = time.Since(startTime).Seconds()
		return result
	}

	result.Success = updateResult.Success
	if updateResult.Success || mgr.ID == manager.ManagerMise {
		result.Message = updateResult.Message
	}
	if !updateResult.Success {
		result.Error = updateResult.Message
	}
	result.Duration = time.Since(startTime).Seconds()
	applyUpdateMetadata(result, mgr.ID, snapshot, updateResult)
	result.SkippedPackages = updateResult.FailedPackages

	uc.logger.Info(
		ctx, "Manager update completed",
		output.Field{Key: managerFieldKey, Value: mgr.Name},
		output.Field{Key: "success", Value: result.Success},
		output.Field{Key: "updated_packages", Value: len(result.UpdatedPackages)},
		output.Field{Key: "duration_seconds", Value: result.Duration},
	)

	return result
}

// convertStrategy converts DTO strategy to adapter strategy.
func (uc *UseCase) convertStrategy(dtoStrategy dto.UpdateStrategy) output.UpdateStrategy {
	switch dtoStrategy {
	case dto.StrategyLatest:
		return output.StrategyLatest
	case dto.StrategyStable:
		return output.StrategyStable
	case dto.StrategyMinor:
		return output.StrategyMinor
	case dto.StrategyMicro:
		return output.StrategyMicro
	case dto.StrategyFixed:
		return output.StrategyFixed
	default:
		return output.StrategyStable // Default to stable
	}
}
