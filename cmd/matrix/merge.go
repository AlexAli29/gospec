package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func logName(id string) string { return "logs/" + strings.ReplaceAll(id, "/", "-") + ".log" }
func evidence(dir string, v result) ([]byte, error) {
	if v.Log != logName(v.ID) {
		return nil, fmt.Errorf("unexpected evidence path for %s", v.ID)
	}
	file := filepath.Join(dir, v.Log)
	info, err := os.Lstat(file)
	if err != nil || !info.Mode().IsRegular() {
		return nil, fmt.Errorf("missing evidence for %s", v.ID)
	}
	buf, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	if v.Status == "PASS" {
		lines := strings.Split(strings.TrimSpace(string(buf)), "\n")
		if lines[len(lines)-1] != "PASS "+v.ID || !strings.Contains(string(buf), "Contract SHA256 ") {
			return nil, fmt.Errorf("invalid pass record for %s", v.ID)
		}
	}
	return buf, nil
}

// Each shard must contain the full obligation list. Only NOT_RUN entries may
// overlap. Verify metadata and evidence before touching any output report.
func mergeReports(expected report, dirs []string, dest string) (report, error) {
	index := map[string]int{}
	for i, v := range expected.Results {
		index[v.ID] = i
	}
	logs := map[string][]byte{}
	out := expected
	out.Results = append([]result(nil), expected.Results...)
	for _, dir := range dirs {
		raw, err := os.ReadFile(filepath.Join(dir, "matrix.json"))
		if err != nil {
			return report{}, err
		}
		var part report
		if err = json.Unmarshal(raw, &part); err != nil {
			return report{}, err
		}
		if part.Tree != expected.Tree || part.OS != expected.OS || part.Go != expected.Go || part.Node != expected.Node || len(part.Results) != len(index) {
			return report{}, fmt.Errorf("incompatible inputs in %s", dir)
		}
		seen := map[string]bool{}
		for _, v := range part.Results {
			i, ok := index[v.ID]
			if !ok || seen[v.ID] {
				return report{}, fmt.Errorf("unknown or duplicate result %s", v.ID)
			}
			seen[v.ID] = true
			meta := v
			meta.Seconds = 0
			meta.Log = ""
			meta.Status = "NOT_RUN"
			if meta != expected.Results[i] {
				return report{}, fmt.Errorf("profile drift for %s", v.ID)
			}
			if v.Status == "NOT_RUN" {
				continue
			}
			if v.Status != "PASS" && v.Status != "FAIL" {
				return report{}, fmt.Errorf("invalid execution status %s", v.Status)
			}
			if out.Results[i].Status != "NOT_RUN" {
				return report{}, fmt.Errorf("overlapping execution %s", v.ID)
			}
			log, err := evidence(dir, v)
			if err != nil {
				return report{}, err
			}
			out.Results[i] = v
			logs[v.Log] = log
		}
	}
	if err := os.MkdirAll(filepath.Join(dest, "logs"), 0755); err != nil {
		return report{}, err
	}
	for path, data := range logs {
		if err := os.WriteFile(filepath.Join(dest, path), data, 0644); err != nil {
			return report{}, err
		}
	}
	return out, nil
}
