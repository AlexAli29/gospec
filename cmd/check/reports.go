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
)

type audit struct {
	Status  string   `json:"govulncheck"`
	Notices []string `json:"additional_findings"`
}

func scanArguments() []string {
	args := []string{"-show", "verbose", "./..."}
	if db := os.Getenv("GOSPEC_VULNDB"); db != "" {
		return append([]string{"-db", db}, args...)
	}
	return args
}

func scan(bin, dir string) audit {
	fmt.Println(dir, "govulncheck -show verbose ./...")
	cmd := exec.Command(filepath.Join(bin, "govulncheck"), scanArguments()...)
	cmd.Dir = dir
	data, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Fprint(os.Stderr, string(data))
		check(err)
	}
	notices := regexp.MustCompile(`(?m)^Vulnerability #[0-9]+: (GO-[0-9]+-[0-9]+)`).FindAllSubmatch(data, -1)
	result := audit{Status: "PASS", Notices: []string{}}
	for _, notice := range notices {
		result.Notices = append(result.Notices, string(notice[1]))
	}
	if len(result.Notices) > 0 {
		fmt.Println(dir, "Additional module or package findings", result.Notices)
	}
	return result
}

func report(name string, value any) {
	data, err := json.MarshalIndent(value, "", "  ")
	check(err)
	check(os.WriteFile(filepath.Join("reports", name), append(data, '\n'), 0644))
}

type statementCounts struct {
	Total   int `json:"total"`
	Covered int `json:"covered"`
}

func countStatements(data []byte) (map[string]statementCounts, error) {
	result := make(map[string]statementCounts)
	for _, row := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if strings.HasPrefix(row, "mode: ") {
			continue
		}
		columns := strings.Fields(row)
		if len(columns) != 3 {
			return nil, fmt.Errorf("invalid coverage row %q", row)
		}
		name, _, ok := strings.Cut(columns[0], ":")
		n, err := strconv.Atoi(columns[1])
		visits, vErr := strconv.Atoi(columns[2])
		if !ok || err != nil || vErr != nil || n < 0 || visits < 0 {
			return nil, fmt.Errorf("invalid coverage counters %q", row)
		}
		pkg := filepath.ToSlash(filepath.Dir(name))
		c := result[pkg]
		c.Total += n
		if visits > 0 {
			c.Covered += n
		}
		result[pkg] = c
	}
	return result, nil
}

func cover(profile string) {
	data, err := os.ReadFile(profile)
	check(err)
	result, err := countStatements(data)
	check(err)
	report("coverage.json", result)
	cmd := exec.Command("go", "tool", "cover", "-func="+profile)
	cmd.Stderr = os.Stderr
	functions, err := cmd.Output()
	check(err)
	check(os.WriteFile("reports/coverage.txt", functions, 0644))
	core := result["github.com/AlexAli29/gospec"]
	if core.Total == 0 || core.Covered*100 < 90*core.Total {
		check(fmt.Errorf("core below 90%% coverage: %d/%d", core.Covered, core.Total))
	}
}
