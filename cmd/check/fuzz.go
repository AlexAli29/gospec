package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

type fuzzResult struct {
	Seconds    float64 `json:"seconds"`
	Executions int     `json:"executions"`
	Status     string  `json:"status"`
}

func fuzz() error {
	duration := os.Getenv("FUZZTIME")
	if duration == "" {
		duration = "5s"
	}
	interval, err := time.ParseDuration(duration)
	if err != nil || interval <= 0 {
		return fmt.Errorf("invalid FUZZTIME %q", duration)
	}
	jobs := 1
	if n := os.Getenv("FUZZ_JOBS"); n != "" {
		jobs, err = strconv.Atoi(n)
		if err != nil || jobs < 1 || jobs > 12 {
			return fmt.Errorf("invalid FUZZ_JOBS %q", n)
		}
	}
	out := filepath.Join(".work", "fuzz")
	if interval >= 10*time.Minute {
		out = "reports"
	}
	if err = os.MkdirAll(out, 0755); err != nil {
		return err
	}
	cache, err := os.MkdirTemp("", "gospec-fuzz-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(cache)
	cmd := exec.Command("go", "test", "-list", "^Fuzz", ".")
	data, err := cmd.Output()
	if err != nil {
		return err
	}
	counts := regexp.MustCompile(`execs: ([0-9]+)`)
	names := regexp.MustCompile(`^Fuzz[A-Za-z0-9_]+$`)
	results := map[string]fuzzResult{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, jobs)
	for _, name := range strings.Split(string(data), "\n") {
		if !names.MatchString(name) {
			continue
		}
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			start := time.Now()
			fmt.Println("Starting", name, "for", duration)
			c := exec.Command("go", "test", "-run=^$", "-parallel=1", "-fuzz=^"+name+"$", "-fuzztime="+duration, ".", "-args", "-test.fuzzcachedir="+cache)
			c.Env = append(os.Environ(), "GOMAXPROCS=1", "GOMEMLIMIT=600MiB")
			log, err := c.CombinedOutput()
			result := fuzzResult{Seconds: time.Since(start).Seconds(), Status: "FAIL"}
			for _, m := range counts.FindAllSubmatch(log, -1) {
				result.Executions, _ = strconv.Atoi(string(m[1]))
			}
			if err == nil && result.Executions > 0 && result.Seconds >= interval.Seconds() {
				result.Status = "PASS"
			} else {
				fmt.Fprintln(os.Stderr, name, err, string(log))
			}
			mu.Lock()
			defer mu.Unlock()
			results[name] = result
			fmt.Println(result.Status, name, result.Executions)
		})
	}
	wg.Wait()
	if len(results) == 0 {
		return fmt.Errorf("no fuzz targets found")
	}
	report, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(out, "fuzz.json"), append(report, '\n'), 0644); err != nil {
		return err
	}
	for name, r := range results {
		if r.Status != "PASS" {
			return fmt.Errorf("failed fuzz target %s", name)
		}
	}
	return nil
}
