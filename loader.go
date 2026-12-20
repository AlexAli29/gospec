package gospec

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/mod/modfile"
	"golang.org/x/tools/go/packages"
)

// Discover workspace members without executing application code. A command
// started in a member stays scoped to that member and its local imports.
func (b *Builder) workspace() (string, *modfile.WorkFile, error) {
	explicit := os.Getenv("GOWORK")
	if explicit == "off" {
		return "", nil, nil
	}
	dir, err := filepath.Abs(b.dir)
	if err != nil {
		return "", nil, err
	}
	for {
		path := filepath.Join(dir, "go.work")
		if explicit != "" && explicit != "auto" {
			path = explicit
		}
		raw, err := os.ReadFile(path)
		if err == nil {
			work, err := modfile.ParseWork(path, raw, nil)
			return filepath.Dir(path), work, err
		}
		if !os.IsNotExist(err) || path == explicit {
			return "", nil, err
		}
		if filepath.Dir(dir) == dir {
			return "", nil, nil
		}
		dir = filepath.Dir(dir)
	}
}
func (b *Builder) packagePatterns() ([]string, []string, error) {
	patterns := slices.Clone(b.patterns)
	var roots []string
	base, work, err := b.workspace()
	if err != nil {
		return nil, nil, err
	}
	dir, err := filepath.Abs(b.dir)
	if err != nil {
		return nil, nil, err
	}
	modules := []string{dir}
	if work != nil {
		expand := base == dir && slices.Equal(patterns, []string{"./..."})
		if expand {
			patterns = nil
		}
		for _, module := range work.Use {
			path := module.Path
			if !filepath.IsAbs(path) {
				path = filepath.Join(base, path)
			}
			modules = append(modules, path)
			if expand {
				rel, err := filepath.Rel(dir, path)
				if err != nil {
					return nil, nil, err
				}
				if rel == "." {
					patterns = append(patterns, "./...")
				} else {
					patterns = append(patterns, "./"+filepath.ToSlash(rel)+"/...")
				}
			}
		}
		for _, r := range work.Replace {
			if r.New.Version == "" {
				roots = append(roots, r.Old.Path)
			}
		}
	}
	for _, dir := range modules {
		path := filepath.Join(dir, "go.mod")
		raw, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		mod, err := modfile.Parse(path, raw, nil)
		if err != nil {
			continue
		} // packages.Load reports the original parse error.
		if work != nil && mod.Module != nil {
			roots = append(roots, mod.Module.Mod.Path)
		}
		for _, r := range mod.Replace {
			if r.New.Version == "" {
				roots = append(roots, r.Old.Path)
			}
		}
	}
	return patterns, roots, nil
}

// Load local replacements in the same go/types universe as their callers.
// Third-party framework dependencies stay in export-data mode.
func (b *Builder) load(cfg *packages.Config) ([]*packages.Package, error) {
	patterns, roots, err := b.packagePatterns()
	if err != nil {
		return nil, err
	}
	if len(roots) > 0 {
		metadata := *cfg
		metadata.Mode = packages.NeedName | packages.NeedImports | packages.NeedDeps
		pkgs, err := packages.Load(&metadata, patterns...)
		if err != nil {
			return nil, err
		}
		packages.Visit(pkgs, func(p *packages.Package) bool {
			// Keep the documentation handler in export-data mode even with
			// a local replace. Its routes and validator are not application code.
			if p.PkgPath == "github.com/AlexAli29/gospec/swaggerui" {
				return false
			}
			for _, root := range roots {
				if p.PkgPath == root || strings.HasPrefix(p.PkgPath, root+"/") {
					if !slices.Contains(patterns, p.PkgPath) {
						patterns = append(patterns, p.PkgPath)
					}
					break
				}
			}
			return true
		}, nil)
	}
	if err := cfg.Context.Err(); err != nil {
		return nil, err
	}
	return packages.Load(cfg, patterns...)
}
