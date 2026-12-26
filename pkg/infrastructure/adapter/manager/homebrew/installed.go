package homebrew

import (
	"context"
	"sort"
	"strings"

	"github.com/gizzahub/gzh-cli-package-manager/pkg/infrastructure/adapter/manager/cmdutil"
)

// installedPackages is one observation of what Homebrew has installed.
type installedPackages struct {
	// versions maps the full name of a formula or cask to its installed versions.
	// The kind is part of the key because a formula and a cask can share a name.
	versions map[packageKey]string
	// names maps every accepted spelling of a package to its full name. Homebrew
	// itself mixes them: brew outdated prints full formula names but short casks.
	names map[packageKey]packageKey
}

const (
	kindFormula = "formula"
	kindCask    = "cask"
)

type packageKey struct {
	kind string
	name string
}

// installedVersions reads brew info rather than brew list --versions, which
// fails as a whole when a single cask has damaged installation records.
func (a *Adapter) installedVersions(ctx context.Context) (*installedPackages, error) {
	r, execErr := a.executor.Execute(ctx, "brew", "info", "--json=v2", "--installed")
	if err := cmdutil.CheckResult(r, execErr, "list installed brew packages"); err != nil {
		return nil, err
	}
	var payload struct {
		Formulae []struct {
			Name      string   `json:"name"`
			FullName  string   `json:"full_name"`
			Aliases   []string `json:"aliases"`
			OldNames  []string `json:"oldnames"`
			Installed []struct {
				Version string `json:"version"`
			} `json:"installed"`
		} `json:"formulae"`
		Casks []struct {
			Token     string   `json:"token"`
			FullToken string   `json:"full_token"`
			OldTokens []string `json:"old_tokens"`
			Installed string   `json:"installed"`
		} `json:"casks"`
	}
	if err := cmdutil.UnmarshalJSON(r, &payload, "parse installed brew packages"); err != nil {
		return nil, err
	}

	installed := &installedPackages{versions: map[packageKey]string{}, names: map[packageKey]packageKey{}}
	for i := range payload.Casks {
		cask := &payload.Casks[i]
		installed.add(kindCask, cask.Installed, cask.FullToken, cask.Token, cask.OldTokens)
	}
	for i := range payload.Formulae {
		formula := &payload.Formulae[i]
		versions := make([]string, 0, len(formula.Installed))
		for _, item := range formula.Installed {
			versions = append(versions, item.Version)
		}
		sort.Strings(versions)
		installed.add(kindFormula, strings.Join(versions, "/"), formula.FullName, formula.Name,
			append(formula.Aliases, formula.OldNames...))
	}
	return installed, nil
}

func (p *installedPackages) add(kind, version, fullName, name string, others []string) {
	if fullName == "" {
		fullName = name
	}
	key := packageKey{kind, fullName}
	p.versions[key] = version
	spellings := append([]string{fullName, name}, others...)
	for _, spelling := range spellings {
		p.names[packageKey{kind, spelling}] = key
	}
	// find looks names up in lower case. An entry already spelled that way keeps
	// its place, as it is the one Homebrew would choose.
	for _, spelling := range spellings {
		lower := packageKey{kind, strings.ToLower(spelling)}
		if _, taken := p.names[lower]; !taken {
			p.names[lower] = key
		}
	}
}

// find resolves a name as Homebrew does: ignoring case, and with a formula
// winning over a cask. Homebrew does not lower-case arguments that contain a
// slash up front, but it still ignores case when it resolves a tap-qualified
// name. Real paths never match an installed name in either case.
func (p *installedPackages) find(name string) (packageKey, bool) {
	name = strings.ToLower(name)
	if key, ok := p.names[packageKey{kindFormula, name}]; ok {
		return key, true
	}
	key, ok := p.names[packageKey{kindCask, name}]
	return key, ok
}

// split separates the selected packages into installed and missing ones.
func (p *installedPackages) split(selected []string) (present, missing []string) {
	for _, name := range selected {
		if _, ok := p.find(name); ok {
			present = append(present, name)
		} else {
			missing = append(missing, name)
		}
	}
	return present, missing
}

// changedSince lists packages whose installed version differs from before,
// including dependencies that Homebrew installed or upgraded along the way.
func (p *installedPackages) changedSince(before *installedPackages) []string {
	changed := []string{}
	for key, version := range p.versions {
		if before.versions[key] != version {
			changed = append(changed, key.name)
		}
	}
	sort.Strings(changed)
	return changed
}
