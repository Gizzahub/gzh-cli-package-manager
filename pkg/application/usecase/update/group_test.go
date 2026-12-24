package update

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/gizzahub/gzh-cli-package-manager/pkg/application/dto"
	"github.com/gizzahub/gzh-cli-package-manager/pkg/application/port/output"
	"github.com/gizzahub/gzh-cli-package-manager/pkg/domain/manager"
)

// absentAdapter is a manager that is not installed on this machine.
type absentAdapter struct{ mockAdapter }

func (*absentAdapter) Detect(context.Context) (bool, error) { return false, nil }

func groupUseCase(t *testing.T, adapters map[manager.ManagerID]output.ManagerAdapter) *UseCase {
	t.Helper()
	repo := &mockRepository{findByIDFunc: func(context.Context, manager.ManagerID) (*manager.Manager, error) {
		t.Error("a group must not run the full manager lookup")
		return nil, errors.New("unexpected lookup")
	}}
	return NewUseCase(repo, &mockLogger{}, adapters, nil)
}

func groupRequest() *dto.UpdateRequest {
	return &dto.UpdateRequest{
		Group:      "ai",
		ManagerIDs: []manager.ManagerID{manager.ManagerHomebrew, manager.ManagerMise},
		Policies: map[manager.ManagerID]dto.UpdatePolicy{
			manager.ManagerHomebrew: {Strategy: dto.StrategyStable, Packages: []string{"codex"}},
			manager.ManagerMise:     {Strategy: dto.StrategyStable, MiseTools: []string{"go"}},
		},
	}
}

func TestGroupUpdatesSelectedPackagesOfInstalledManagers(t *testing.T) {
	var packages []string
	brew := &mockAdapter{updateFunc: func(_ context.Context, opts output.UpdateOptions) (*output.UpdateResult, error) {
		packages = opts.Packages
		return &output.UpdateResult{Success: true}, nil
	}}
	uc := groupUseCase(t, map[manager.ManagerID]output.ManagerAdapter{
		manager.ManagerHomebrew: brew, manager.ManagerMise: &absentAdapter{},
	})
	resp, err := uc.Update(context.Background(), groupRequest())
	if err != nil {
		t.Fatal(err)
	}
	if resp.Summary.TotalManagers != 1 || !slices.Equal(packages, []string{"codex"}) {
		t.Fatalf("summary=%#v packages=%v", resp.Summary, packages)
	}
}

func TestGroupFailsWhenNoManagerIsInstalled(t *testing.T) {
	uc := groupUseCase(t, map[manager.ManagerID]output.ManagerAdapter{
		manager.ManagerHomebrew: &absentAdapter{}, manager.ManagerMise: &absentAdapter{},
	})
	if _, err := uc.Update(context.Background(), groupRequest()); err == nil {
		t.Fatal("a group without installed managers must not report success")
	}
}
