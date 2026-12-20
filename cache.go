package gospec

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"runtime"
	"slices"
	"sync"
)

// Cache keeps one successful immutable result. Each lookup first asks the
// build system for the exact packages and transitive compilation identities.
type Cache struct {
	mu     sync.Mutex
	digest [32]byte
	key    [32]byte
	data   []byte
	hits   int
}

func (b *Builder) Cache(cache *Cache) *Builder { b.cache = cache; return b }
func (c *Cache) Hits() int                     { c.mu.Lock(); defer c.mu.Unlock(); return c.hits }
func (c *Cache) get(key [32]byte) []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	if key == c.key && c.data != nil && c.digest == sha256.Sum256(c.data) {
		c.hits++
		return bytes.Clone(c.data)
	}
	return nil
}
func (c *Cache) put(key [32]byte, data []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.key = key
	c.digest = sha256.Sum256(data)
	c.data = bytes.Clone(data)
}
func (b *Builder) identity(ctx context.Context) ([32]byte, bool) {
	var zero [32]byte
	if b.cache == nil || b.evidence != nil || len(b.rules)+len(b.operations)+len(b.plugins) > 0 {
		return zero, false
	}
	args := []string{"list", "-deps", "-export", "-json=ImportPath,BuildID,Dir,GoFiles,CgoFiles,Module"}
	args = append(args, b.flags()...)
	if b.tests {
		args = append(args, "-test")
	}
	patterns, _, err := b.packagePatterns()
	if err != nil {
		return zero, false
	}
	args = append(args, patterns...)
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = b.dir
	// Preserve the workspace's logical path in PWD, as go/packages does.
	cmd.Env = environment(cmd.Environ())
	raw, err := cmd.Output()
	if err != nil {
		return zero, false
	}
	h := sha256.New()
	opts := []*bool{}
	for _, p := range []policy{b.input, b.output} {
		opts = append(opts, p.required, p.pointers, p.maps, p.slices, p.empty, p.zero)
	}
	if json.NewEncoder(h).Encode([]any{runtime.Version(), b.dir, b.title, b.version, b.dialect, b.format, b.strict, b.tags, b.tests, b.patterns, b.validation, b.naming, b.wireTypes, b.identities, b.aliases, b.limits, b.disabled, b.adapters, opts}) != nil {
		return zero, false
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	var rows []string
	for {
		var pkg struct {
			ImportPath, BuildID, Dir string
			GoFiles, CgoFiles        []string
			Module                   json.RawMessage
		}
		err := dec.Decode(&pkg)
		if err == io.EOF {
			break
		}
		if err != nil {
			return zero, false
		}
		rows = append(rows, fmt.Sprintf("%q %q %q %q %q %s", pkg.ImportPath, pkg.BuildID, pkg.Dir, pkg.GoFiles, pkg.CgoFiles, pkg.Module))
	}
	slices.Sort(rows)
	for _, s := range rows {
		fmt.Fprintln(h, s)
	}
	return [32]byte(h.Sum(nil)), len(rows) > 0
}
func environment(base []string) []string {
	return append(base, "GOPACKAGESDRIVER=off", "GOTOOLCHAIN=local", "GOFLAGS=")
}
