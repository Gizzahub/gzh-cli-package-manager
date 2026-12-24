// Package config loads persisted gz-pm update preferences.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/gizzahub/gzh-cli-package-manager/pkg/application/dto"
	"github.com/gizzahub/gzh-cli-package-manager/pkg/application/port/output"
	"github.com/gizzahub/gzh-cli-package-manager/pkg/domain/manager"
)

// Policy uses pointers to distinguish omitted values from explicit false.
type Policy struct {
	// Enabled false leaves the manager out of --all. Naming it explicitly still runs it.
	Enabled   *bool              `yaml:"enabled"`
	Strategy  dto.UpdateStrategy `yaml:"strategy"`
	Bump      *bool              `yaml:"bump"`
	Directory *string            `yaml:"directory"`
	Local     *bool              `yaml:"local"`
	Tools     []string           `yaml:"tools"`
	Packages  []string           `yaml:"packages"`
}

// Group selects packages per manager, to be updated together by name.
type Group map[manager.ManagerID][]string

// UpdateConfig stores defaults, per-manager update policies and named groups.
type UpdateConfig struct {
	Version  int                          `yaml:"version"`
	Defaults Policy                       `yaml:"defaults"`
	Managers map[manager.ManagerID]Policy `yaml:"managers"`
	Groups   map[string]Group             `yaml:"groups"`
}

// DefaultPath follows XDG_CONFIG_HOME, including on macOS.
func DefaultPath() (string, error) {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("locate gz-pm configuration: %w", err)
		}
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "gz-pm", "config.yaml"), nil
}

// Load reads strict YAML. Only a missing implicit default file is optional.
func Load(path string, explicit bool) (*UpdateConfig, error) {
	// #nosec G304 -- The CLI-selected or XDG config path is intentionally user-controlled; contents are decoded as strict data-only YAML, never executed.
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) && !explicit {
			return &UpdateConfig{}, nil
		}
		return nil, fmt.Errorf("read update config %s: %w", path, err)
	}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	var cfg UpdateConfig
	if err := decoder.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("decode update config %s: %w", path, err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("update config must contain one YAML document")
	}
	if cfg.Version != 1 {
		return nil, fmt.Errorf("unsupported update config version %d (expected 1)", cfg.Version)
	}
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (cfg *UpdateConfig) validate() error {
	if err := dto.ValidateUpdateStrategy(cfg.Defaults.Strategy); err != nil {
		return fmt.Errorf("update config defaults: %w", err)
	}
	if cfg.Defaults.Bump != nil && *cfg.Defaults.Bump {
		return fmt.Errorf("set bump in managers.mise, not in global defaults")
	}
	if cfg.Defaults.Directory != nil || cfg.Defaults.Local != nil || cfg.Defaults.Tools != nil || cfg.Defaults.Packages != nil {
		return fmt.Errorf("directory, local, tools and packages belong in a manager policy")
	}
	ids := make([]string, 0, len(cfg.Managers))
	for id := range cfg.Managers {
		ids = append(ids, string(id))
	}
	sort.Strings(ids)
	for _, key := range ids {
		id := manager.ManagerID(key)
		policy := cfg.Managers[id]
		if err := validateManagerPolicy(id, policy); err != nil {
			return err
		}
	}
	for _, name := range cfg.groupNames() {
		if err := validateGroup(cfg.Groups[name]); err != nil {
			return fmt.Errorf("update config group %q: %w", name, err)
		}
	}
	return nil
}

func validateGroup(group Group) error {
	if len(group) == 0 {
		return fmt.Errorf("must select at least one manager")
	}
	for id, packages := range group {
		if id != manager.ManagerHomebrew && id != manager.ManagerMise {
			return fmt.Errorf("%s: groups support only brew and mise", id)
		}
		if len(packages) == 0 {
			return fmt.Errorf("%s: must select at least one package", id)
		}
		if err := output.ValidateToolSelection(packages); err != nil {
			return fmt.Errorf("%s: %w", id, err)
		}
		for _, name := range packages {
			if strings.HasPrefix(name, "-") {
				return fmt.Errorf("%s: %q is an option, not a package name", id, name)
			}
		}
	}
	return nil
}

func (cfg *UpdateConfig) groupNames() []string {
	names := make([]string, 0, len(cfg.Groups))
	for name := range cfg.Groups {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Group returns a named group, or an error that lists the defined names.
func (cfg *UpdateConfig) Group(name string) (Group, error) {
	if group, ok := cfg.Groups[name]; ok {
		return group, nil
	}
	if len(cfg.Groups) == 0 {
		return nil, fmt.Errorf("group %q is not defined: the update config has no groups", name)
	}
	return nil, fmt.Errorf("group %q is not defined (defined: %s)", name, strings.Join(cfg.groupNames(), ", "))
}

// Disabled lists the managers that --all must leave out.
func (cfg *UpdateConfig) Disabled() []manager.ManagerID {
	var disabled []manager.ManagerID
	for _, id := range knownManagers {
		enabled := cfg.Defaults.Enabled
		if policy := cfg.Managers[id]; policy.Enabled != nil {
			enabled = policy.Enabled
		}
		if enabled != nil && !*enabled {
			disabled = append(disabled, id)
		}
	}
	return disabled
}

//nolint:gocritic // Decoder-owned values are intentionally not mutated while validating.
func validateManagerPolicy(id manager.ManagerID, policy Policy) error {
	if policy.Tools != nil && len(policy.Tools) == 0 {
		return fmt.Errorf("%s: tools selection must not be empty; omit tools to select all", id)
	}
	if policy.Packages != nil && len(policy.Packages) == 0 {
		return fmt.Errorf("%s: packages selection must not be empty; omit packages to select all", id)
	}
	if !slices.Contains(knownManagers, id) {
		return fmt.Errorf("unknown manager %q in update config", id)
	}
	if err := dto.ValidateUpdateStrategy(policy.Strategy); err != nil {
		return fmt.Errorf("update config manager %s: %w", id, err)
	}
	if id != manager.ManagerMise && (policy.Bump != nil || policy.Directory != nil || policy.Local != nil || policy.Tools != nil) {
		return fmt.Errorf("%s: bump, directory, local and tools are mise-only settings", id)
	}
	if policy.Packages != nil && id != manager.ManagerHomebrew {
		return fmt.Errorf("%s: packages selection is currently supported only by brew", id)
	}
	return nil
}

var knownManagers = []manager.ManagerID{
	manager.ManagerHomebrew, manager.ManagerASDF, manager.ManagerMise, manager.ManagerNPM,
	manager.ManagerPip, manager.ManagerCargo, manager.ManagerApt, manager.ManagerPacman,
	manager.ManagerWinget, manager.ManagerScoop, manager.ManagerChocolatey,
}

// Resolve applies defaults followed by the requested manager's overrides.
func (cfg *UpdateConfig) Resolve(id manager.ManagerID) dto.UpdatePolicy {
	policy := dto.UpdatePolicy{Strategy: dto.StrategyStable}
	apply(&policy, cfg.Defaults)
	apply(&policy, cfg.Managers[id])
	return policy
}

//nolint:gocritic // Apply reads a complete immutable policy value.
func apply(target *dto.UpdatePolicy, source Policy) {
	if source.Strategy != "" {
		target.Strategy = source.Strategy
	}
	if source.Bump != nil {
		target.Bump = *source.Bump
	}
	if source.Directory != nil {
		target.MiseDir = *source.Directory
	}
	if source.Local != nil {
		target.MiseLocal = *source.Local
	}
	if source.Tools != nil {
		target.MiseTools = source.Tools
	}
	if source.Packages != nil {
		target.Packages = source.Packages
	}
}
