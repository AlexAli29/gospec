// Command matrix enumerates the acceptance set and records independent runs.
package main

import (
	"crypto/sha256"
	"encoding/json"
	"encoding/xml"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/AlexAli29/gospec/internal/registry"
)

type result struct {
	ID, Framework, Version, Adapter, Profile, Codegen, Dialect, Codec, Scenario, Command, Status, Log string
	Seconds                                                                                           float64
}
type report struct {
	Tree, OS, Go, Node string
	Results            []result
}
type testCase struct {
	Name    string  `xml:"name,attr"`
	Time    float64 `xml:"time,attr"`
	Skipped *string `xml:"skipped,omitempty"`
	Failure *string `xml:"failure,omitempty"`
}
type suite struct {
	XMLName  xml.Name   `xml:"testsuite"`
	Tests    int        `xml:"tests,attr"`
	Failures int        `xml:"failures,attr"`
	Skipped  int        `xml:"skipped,attr"`
	Cases    []testCase `xml:"testcase"`
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func fingerprint() string {
	hash := sha256.New()
	check(filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != "." && (strings.HasPrefix(d.Name(), ".") || strings.HasPrefix(d.Name(), "run-") || slices.Contains([]string{"reports", "node_modules", "dist"}, d.Name())) {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || strings.HasSuffix(path, ".md") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		fmt.Fprintf(hash, "%q %x\n", filepath.ToSlash(path), sha256.Sum256(data))
		return nil
	}))
	return fmt.Sprintf("%x", hash.Sum(nil))
}
func main() {
	tree := flag.Bool("fingerprint", false, "print the source and dependency digest")
	plan := flag.Bool("plan", false, "print plan")
	run := flag.Bool("run", false, "run implemented cells")
	id := flag.String("id", "", "exact server, profile or cell ID")
	full := flag.Bool("full", false, "require every cell")
	merge := flag.String("merge", "", "comma-separated shard directories with matching inputs")
	resume := flag.Bool("resume", false, "reuse passing cells with identical fingerprint")
	workers := flag.Int("j", 3, "concurrent servers")
	shard := flag.Int("shard", 0, "zero-based shard")
	count := flag.Int("shards", 1, "number of shards")
	dest := flag.String("out", "reports", "output directory")
	flag.Parse()
	if *tree {
		fmt.Println(fingerprint())
		return
	}
	if *plan {
		fmt.Print(registry.Plan())
		return
	}
	cells := registry.Cells()
	if !*run && *merge == "" {
		for _, v := range cells {
			fmt.Println(v)
		}
		return
	}
	if *merge != "" && (*run || *resume || *id != "" || *count != 1 || *shard != 0) {
		check(fmt.Errorf("use -merge independently of execution flags"))
	}
	if *workers < 1 || *workers > 12 || *count < 1 || *shard < 0 || *shard >= *count {
		check(fmt.Errorf("invalid parallelism or shard"))
	}
	check(os.MkdirAll(*dest+"/logs", 0755))
	node, err := exec.Command("node", "--version").Output()
	check(err)
	r := report{Tree: fingerprint(), OS: runtime.GOOS + "/" + runtime.GOARCH, Go: runtime.Version(), Node: strings.TrimSpace(string(node))}
	prior := map[string]result{}
	if *resume {
		raw, err := os.ReadFile(*dest + "/matrix.json")
		check(err)
		var prev report
		check(json.Unmarshal(raw, &prev))
		if prev.Tree != r.Tree || prev.OS != r.OS || prev.Node != r.Node || prev.Go != r.Go {
			check(fmt.Errorf("input fingerprint changed; omit -resume"))
		}
		for _, v := range prev.Results {
			if v.Status == "PASS" {
				_, err := evidence(*dest, v)
				if err != nil {
					continue
				}
				prior[v.ID] = v
			}
		}
	}
	targets := map[string]registry.Target{}
	for _, t := range registry.Targets {
		if t.Group == "server" {
			targets[t.ID] = t
		}
	}
	var jobs []int
	for i, key := range cells {
		server, profile, _ := strings.Cut(key, "/")
		target := targets[server]
		v := result{ID: key, Framework: target.Module, Adapter: server, Version: target.Version, Profile: profile, Scenario: "common", Dialect: "3.1.2", Codec: "JSON", Status: "NOT_RUN", Command: "go run ./cmd/matrix -run -id " + key}
		if strings.HasPrefix(profile, "F01") || strings.HasPrefix(profile, "F02") || strings.HasPrefix(profile, "F03") {
			v.Codegen = "orval@8.54.0"
			if profile == "F03-vue-query" {
				v.Codegen += " + @tanstack/vue-query@5.90.7"
			}
			if profile == "F02-react-query" {
				v.Codegen += " + @tanstack/react-query@5.108.9"
			}
		}
		if profile == "F04-openapi-fetch" {
			v.Codegen = "openapi-typescript@7.13.0 + openapi-fetch@0.17.0"
		}
		if strings.HasPrefix(profile, "F05-") {
			v.Codegen = "@hey-api/openapi-ts@0.99.0"
		}
		switch profile {
		case "F05-sdk", "F05-tanstack":
			v.Codegen = "@hey-api/openapi-ts@0.87.0 + @hey-api/client-fetch@0.13.1"
		case "F06-client", "F06-react-query", "F06-zod":
			v.Codegen = "Kubb@4.39.3"
		case "F07-fetch", "F08-axios", "F09-angular":
			v.Codegen = "OpenAPI Generator@7.28.0"
		case "F10-rtk":
			v.Codegen = "@rtk-query/codegen-openapi@2.2.0 + @reduxjs/toolkit@1.7.2"
			v.Dialect = "3.0.4"
		case "F12-fetch":
			v.Codegen = "NSwag@14.8.0"
			v.Dialect = "3.0.4"
		}
		if strings.HasPrefix(profile, "F11-") {
			v.Codegen = "swagger-typescript-api@13.15.0 (strict transport template)"
		}
		if old, ok := prior[key]; ok {
			v = old
		}
		r.Results = append(r.Results, v)
		if *id != "" && *id != key && *id != server && *id != profile || i%*count != *shard {
			continue
		}
		if _, err := os.Stat("integration/" + server + "/main.go"); err == nil && v.Codegen != "" {
			jobs = append(jobs, i)
		}
	}
	if *merge != "" {
		r, err = mergeReports(r, strings.Split(*merge, ","), *dest)
		check(err)
		jobs = nil
	} else if len(jobs) == 0 {
		check(fmt.Errorf("no runnable cells for selection"))
	}
	var wg sync.WaitGroup
	var checkpoint sync.Mutex
	save := func() {
		data, err := json.MarshalIndent(r, "", "  ")
		check(err)
		tmp := *dest + "/matrix.tmp"
		check(os.WriteFile(tmp, data, 0644))
		check(os.Rename(tmp, *dest+"/matrix.json"))
	}
	save()
	sem := make(chan struct{}, *workers)
	for _, idx := range jobs {
		checkpoint.Lock()
		v := r.Results[idx]
		checkpoint.Unlock()
		if v.Status == "PASS" {
			continue
		}
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			start := time.Now()
			v.Log = logName(v.ID)
			cmd := exec.Command("node", "integration/sdk/test.mjs", v.Adapter, v.Profile)
			log, err := cmd.CombinedOutput()
			v.Seconds = time.Since(start).Seconds()
			v.Status = "FAIL"
			if err == nil && strings.HasSuffix(strings.TrimSpace(string(log)), "PASS "+v.ID) {
				v.Status = "PASS"
			}
			if v.Status == "PASS" {
				evidence := []string{v.Codegen + " OAS " + v.Dialect}
				for _, line := range strings.Split(string(log), "\n") {
					if strings.HasPrefix(line, "Validated ") || strings.HasPrefix(line, "Contract ") || strings.HasPrefix(line, "PASS ") || strings.HasPrefix(line, "Chromium ") || strings.Contains(line, "Orval v") || strings.Contains(line, "orval v") || strings.HasPrefix(line, "✨ openapi-typescript") || strings.HasPrefix(line, "Woohoo!") {
						evidence = append(evidence, line)
					}
				}
				log = []byte(strings.Join(evidence, "\n") + "\n")
			}
			if v.Status == "FAIL" {
				if cwd, err := os.Getwd(); err == nil {
					log = []byte(strings.ReplaceAll(string(log), cwd, "."))
				}
			}
			check(os.WriteFile(*dest+"/"+v.Log, log, 0644))
			checkpoint.Lock()
			r.Results[idx] = v
			save()
			checkpoint.Unlock()
			fmt.Println(v.Status, v.ID)
		})
	}
	wg.Wait()
	save()
	s := suite{Tests: len(cells)}
	for _, v := range r.Results {
		c := testCase{Name: v.ID, Time: v.Seconds}
		switch v.Status {
		case "FAIL":
			s.Failures++
			c.Failure = &v.Log
		case "NOT_RUN":
			s.Skipped++
			c.Skipped = &v.Status
		}
		s.Cases = append(s.Cases, c)
	}
	raw, err := xml.MarshalIndent(s, "", "  ")
	check(err)
	check(os.WriteFile(*dest+"/junit.xml", raw, 0644))
	summary := fmt.Sprintf("# Common HTTP profile\n\nSource digest `%s` on %s, %s, Node %s.\n\n%d expected, %d PASS, %d FAIL, %d NOT_RUN.\n", r.Tree, r.OS, r.Go, r.Node, s.Tests, s.Tests-s.Failures-s.Skipped, s.Failures, s.Skipped)
	fmt.Print(summary)
	check(os.WriteFile(*dest+"/matrix.md", []byte(summary), 0644))
	if s.Failures > 0 || *full && s.Skipped > 0 {
		os.Exit(1)
	}
}
