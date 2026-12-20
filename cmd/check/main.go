// Command check runs project gates from the repository root.
package main

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run(dir string, env []string, args ...string) {
	fmt.Println(dir, strings.Join(args, " "))
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	check(cmd.Run())
}
func modules() []string {
	var dirs []string
	check(filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && path != "." && (strings.HasPrefix(d.Name(), ".") || strings.HasPrefix(d.Name(), "run-") || slices.Contains([]string{"dist", "node_modules", "vendor", "reports"}, d.Name())) {
			return filepath.SkipDir
		}
		if d.Name() == "go.mod" {
			dirs = append(dirs, filepath.Dir(path))
		}
		return nil
	}))
	return dirs
}
func main() {
	if len(os.Args) < 2 {
		check(fmt.Errorf("choose bootstrap, download, test, verify, fuzz or build"))
	}
	action := os.Args[1]
	bin, err := filepath.Abs(".work/bin")
	check(err)
	if action == "bootstrap" {
		run(".", nil, "go", "version")
		run(".", nil, "node", "--version")
		run(".", nil, "npm", "--version")
		check(os.MkdirAll(bin, 0755))
		for _, tool := range []string{"honnef.co/go/tools/cmd/staticcheck@v0.8.2", "golang.org/x/vuln/cmd/govulncheck@v1.11.0"} {
			run(".", []string{"GOBIN=" + bin}, "go", "install", tool)
		}
		for _, dir := range []string{"integration/sdk", "integration/sdk/angular", "integration/sdk/rtk", "integration/sdk/extended"} {
			run(dir, nil, "npm", "ci", "--ignore-scripts", "--no-audit", "--no-fund")
		}
		if runtime.GOOS == "linux" && runtime.GOARCH == "amd64" {
			run(".", nil, "python3", "scripts/client-tools.py")
			run("integration/sdk/node24", nil, "npm", "ci", "--ignore-scripts", "--no-audit", "--no-fund")
		}
		run("integration/sdk", nil, "npm", "ls", "--depth=0")
	}
	if action == "build" {
		check(os.MkdirAll("dist", 0755))
		var sums strings.Builder
		for _, target := range []string{"linux/amd64", "linux/arm64", "darwin/arm64", "darwin/amd64", "windows/amd64"} {
			system, arch, _ := strings.Cut(target, "/")
			name := "gospec-" + system + "-" + arch
			if system == "windows" {
				name += ".exe"
			}
			run(".", []string{"CGO_ENABLED=0", "GOOS=" + system, "GOARCH=" + arch}, "go", "build", "-trimpath", "-buildvcs=false", "-o", "dist/"+name, "./cmd/gospec")
			data, err := os.ReadFile("dist/" + name)
			check(err)
			fmt.Fprintf(&sums, "%x  %s\n", sha256.Sum256(data), name)
		}
		check(os.WriteFile("dist/SHA256SUMS", []byte(sums.String()), 0644))
		return
	}
	if action == "fuzz" {
		check(fuzz())
		return
	}
	audits := map[string]audit{}
	if action == "verify" {
		check(os.MkdirAll("reports", 0755))
		check(os.MkdirAll(".work", 0755))
	}
	for _, dir := range modules() {
		switch action {
		case "bootstrap", "download":
			run(dir, nil, "go", "mod", "download")
		case "test":
			run(dir, nil, "go", "test", "-mod=readonly", "./...")
		case "verify":
			run(dir, nil, "go", "mod", "verify")
			run(dir, nil, "go", "vet", "./...")
			if dir == "." {
				profile := ".work/core.cov"
				run(dir, nil, "go", "test", "-race", "-shuffle=on", "-timeout=20m", "-coverprofile="+profile, "./...")
				cover(profile)
			} else {
				run(dir, nil, "go", "test", "-race", "-shuffle=on", "./...")
			}
			run(dir, nil, filepath.Join(bin, "staticcheck"), "./...")
			audits[filepath.ToSlash(dir)] = scan(bin, dir)
		default:
			check(fmt.Errorf("unknown gate %q on %s", action, runtime.GOOS))
		}
	}
	if action == "verify" {
		report("dependencies.json", audits)
	}
	if action == "test" {
		run("examples/tool", nil, "go", "run", ".")
		run("examples/group-tool", nil, "go", "run", ".", "-tags", "archive")
	}
}
