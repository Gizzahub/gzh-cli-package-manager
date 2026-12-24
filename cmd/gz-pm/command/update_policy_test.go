package command

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/gizzahub/gzh-cli-package-manager/pkg/application/dto"
	"github.com/gizzahub/gzh-cli-package-manager/pkg/domain/manager"
)

const (
	allFlag      = "--all"
	groupFlag    = "--group"
	managersFlag = "--managers"
)

const miseManagerName = "mise"

const configFlag = "--config"

func policyTestCommand(t *testing.T) *cobra.Command {
	t.Helper()
	all, dry, bump, local := updateAll, updateDryRun, updateBump, updateMiseLocal
	managers, strategy, output, dir, path := updateManagers, updateStrategy, updateOutput, updateMiseDir, updateConfigPath
	tools, group := updateMiseTools, updateGroup
	t.Cleanup(func() {
		updateAll, updateDryRun, updateBump, updateMiseLocal = all, dry, bump, local
		updateManagers, updateStrategy, updateOutput, updateMiseDir, updateConfigPath = managers, strategy, output, dir, path
		updateMiseTools, updateGroup = tools, group
	})
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cmd := &cobra.Command{}
	f := cmd.Flags()
	f.BoolVar(&updateAll, "all", false, "")
	f.BoolVar(&updateDryRun, "dry-run", false, "")
	f.BoolVar(&updateBump, "bump", false, "")
	f.BoolVar(&updateMiseLocal, "mise-local", false, "")
	f.StringSliceVar(&updateMiseTools, "mise-tools", nil, "")
	f.StringVar(&updateManagers, "managers", "", "")
	f.StringVarP(&updateGroup, "group", "g", "", "")
	f.StringVar(&updateStrategy, "strategy", "stable", "")
	f.StringVar(&updateOutput, "output", "text", "")
	f.StringVar(&updateMiseDir, "mise-dir", "", "")
	f.StringVar(&updateConfigPath, "config", "", "")
	return cmd
}

func TestUpdateCLIOverridesManagerConfigIncludingFalse(t *testing.T) {
	cmd := policyTestCommand(t)
	path := filepath.Join(t.TempDir(), "config.yaml")
	data := "version: 1\ndefaults:\n  strategy: stable\nmanagers:\n  mise:\n    strategy: minor\n    bump: true\n    directory: /configured\n    local: true\n"
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	args := []string{configFlag, path, managersFlag, miseManagerName, "--strategy", "micro", "--bump=false", "--mise-local=false", "--mise-dir", "/explicit"}
	if err := cmd.ParseFlags(args); err != nil {
		t.Fatal(err)
	}
	req, err := buildUpdateRequest(cmd)
	if err != nil {
		t.Fatal(err)
	}
	policy := req.Policies[manager.ManagerMise]
	if policy.Strategy != dto.StrategyMicro || policy.Bump || policy.MiseLocal || policy.MiseDir != "/explicit" {
		t.Fatalf("policy=%#v", policy)
	}
}

func TestUpdateFlagsRejectInvalidInputsBeforeExecution(t *testing.T) {
	for _, args := range [][]string{
		{managersFlag, miseManagerName, "--strategy", "typo"},
		{allFlag, "--bump"},
		{managersFlag, "mise,brew", "--bump"},
		{managersFlag, miseManagerName, "--output", "yaml"},
		{managersFlag, "mise,"},
		{managersFlag, miseManagerName, configFlag, "/missing/update-config.yaml"},
		{managersFlag, miseManagerName, "--mise-tools="},
		{groupFlag, "ai"},
		{"--group="},
		{groupFlag, "ai", allFlag},
		{groupFlag, "ai", managersFlag, miseManagerName},
		{},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			cmd := policyTestCommand(t)
			if err := cmd.ParseFlags(args); err != nil {
				t.Fatal(err)
			}
			if _, err := buildUpdateRequest(cmd); err == nil {
				t.Fatal("invalid flags accepted")
			}
		})
	}
}

func TestDefaultUpdateDoesNotImplicitlyBump(t *testing.T) {
	cmd := policyTestCommand(t)
	if err := cmd.ParseFlags([]string{managersFlag, miseManagerName}); err != nil {
		t.Fatal(err)
	}
	req, err := buildUpdateRequest(cmd)
	if err != nil || req.Bump || req.Strategy != dto.StrategyStable {
		t.Fatalf("request=%#v err=%v", req, err)
	}
}

func TestMiseScopeCLIWithOtherManagerOverride(t *testing.T) {
	cmd := policyTestCommand(t)
	path := filepath.Join(t.TempDir(), "config.yaml")
	data := "version: 1\nmanagers:\n  brew:\n    strategy: fixed\n  mise:\n    strategy: micro\n    tools: [jq]\n"
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := cmd.ParseFlags([]string{configFlag, path, allFlag, "--mise-local", "--mise-tools", "go,pnpm"}); err != nil {
		t.Fatal(err)
	}
	req, err := buildUpdateRequest(cmd)
	if err != nil {
		t.Fatal(err)
	}
	brew := req.Policies[manager.ManagerHomebrew]
	if brew.MiseLocal || brew.MiseDir != "" || len(brew.MiseTools) != 0 || brew.Strategy != dto.StrategyFixed {
		t.Fatalf("mise scope leaked into brew config: %#v", brew)
	}
	mise := req.Policies[manager.ManagerMise]
	if !mise.MiseLocal || strings.Join(mise.MiseTools, ",") != "go,pnpm" {
		t.Fatalf("mise scope missing: %#v", mise)
	}
}

const groupConfig = `version: 1
managers:
  npm: {enabled: false}
  brew: {enabled: false, packages: [jq]}
groups:
  ai:
    mise: [go]
    brew: [codex, claude-code@latest]
`

func buildGroupConfigRequest(t *testing.T, args ...string) (*dto.UpdateRequest, error) {
	t.Helper()
	cmd := policyTestCommand(t)
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(groupConfig), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := cmd.ParseFlags(append([]string{configFlag, path}, args...)); err != nil {
		t.Fatal(err)
	}
	return buildUpdateRequest(cmd)
}

func TestUpdateGroupSelectsOnlyItsPackages(t *testing.T) {
	req, err := buildGroupConfigRequest(t, "-g", "ai")
	if err != nil {
		t.Fatal(err)
	}
	if req.All || req.Group != "ai" || !slices.Equal(req.ManagerIDs, []manager.ManagerID{manager.ManagerHomebrew, manager.ManagerMise}) {
		t.Fatalf("selection = %#v", req)
	}
	brew, mise := req.Policies[manager.ManagerHomebrew], req.Policies[manager.ManagerMise]
	if !slices.Equal(brew.Packages, []string{"codex", "claude-code@latest"}) || len(brew.MiseTools) != 0 {
		t.Errorf("brew policy = %#v", brew)
	}
	if !slices.Equal(mise.MiseTools, []string{"go"}) || len(mise.Packages) != 0 {
		t.Errorf("mise policy = %#v", mise)
	}
}

func TestUnknownGroupNamesTheDefinedOnes(t *testing.T) {
	_, err := buildGroupConfigRequest(t, groupFlag, "typo")
	if err == nil || !strings.Contains(err.Error(), "defined: ai") {
		t.Fatalf("err = %v", err)
	}
}

func TestDisabledManagersApplyOnlyToAll(t *testing.T) {
	req, err := buildGroupConfigRequest(t, allFlag)
	if err != nil || !slices.Equal(req.Disabled, []manager.ManagerID{manager.ManagerHomebrew, manager.ManagerNPM}) {
		t.Fatalf("--all: request=%#v err=%v", req, err)
	}
	req, err = buildGroupConfigRequest(t, managersFlag, "npm")
	if err != nil || len(req.Disabled) != 0 || !slices.Equal(req.ManagerIDs, []manager.ManagerID{manager.ManagerNPM}) {
		t.Fatalf("--managers npm: request=%#v err=%v", req, err)
	}
}
