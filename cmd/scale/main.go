// Command scale measures whole-project generation with fresh application sources.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/AlexAli29/gospec"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type measurement struct {
	Size                                       int
	Run                                        string
	ElapsedMS, PeakRSSKiB, AllocBytes, Mallocs uint64
	OutputBytes, Hits, Nodes                   int
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}
func peak() uint64 {
	b, _ := os.ReadFile("/proc/self/status")
	for _, line := range strings.Split(string(b), "\n") {
		var n uint64
		if _, err := fmt.Sscanf(line, "VmHWM: %d kB", &n); err == nil {
			return n
		}
	}
	return 0
}
func bench(size int) []measurement {
	dir, err := os.MkdirTemp("", "gospec-scale-")
	check(err)
	defer os.RemoveAll(dir)
	write := func(file, data string) { check(os.WriteFile(filepath.Join(dir, file), []byte(data), 0600)) }
	write("go.mod", "module example.org/scale\n\ngo 1.26.0\n")
	var src strings.Builder
	src.WriteString(`package api
import("encoding/json";"net/http")
type Group struct{ ID string; Children []Group; Product *Product }
type Page[T any] struct{Items []T; Total int}
type Envelope[T any] struct{Data T}
func reply(w http.ResponseWriter,v any){json.NewEncoder(w).Encode(v)}
func handle(w http.ResponseWriter, r *http.Request){reply(w,Envelope[Page[Group]]{})}
func Routes(){
`)
	for i := 0; i < size; i++ {
		fmt.Fprintf(&src, "http.HandleFunc(\"GET /groups/%d\",handle)\n", i)
	}
	src.WriteString("}\n")
	write("api.go", src.String())
	write("model.go", "package api\ntype Product struct{Code string}\n")
	cache := new(gospec.Cache)
	nodes := 0
	b := gospec.New().Dir(dir).Cache(cache).Strict(true).Metrics(func(m gospec.Metrics) { nodes = m.Visits })
	var original []byte
	var results []measurement
	for _, mode := range []string{"cold", "warm", "edit"} {
		if mode == "edit" {
			write("model.go", "package api\ntype Product struct{Code int}\n")
		}
		runtime.GC()
		nodes = 0
		var start, end runtime.MemStats
		runtime.ReadMemStats(&start)
		hits := cache.Hits()
		now := time.Now()
		data, _, err := b.Build(context.Background())
		check(err)
		elapsed := time.Since(now)
		runtime.ReadMemStats(&end)
		result := measurement{size, mode, uint64(elapsed.Milliseconds()), peak(), end.TotalAlloc - start.TotalAlloc, end.Mallocs - start.Mallocs, len(data), cache.Hits() - hits, nodes}
		results = append(results, result)
		if mode == "cold" {
			original = data
		}
		if bytes.Count(data, []byte(`"operationId":`)) != size || bytes.Equal(original, data) != (mode != "edit") || result.Hits != 0 != (mode == "warm") {
			panic("incorrect output or invalidation")
		}
		limits := map[int]int{100: 5, 1000: 12, 10000: 60}
		if elapsed > time.Duration(limits[size])*time.Second || result.PeakRSSKiB > map[int]uint64{100: 1, 1000: 2, 10000: 4}[size]<<20 {
			panic(fmt.Sprintf("budget exceeded: %+v", result))
		}
	}
	return results
}
func main() {
	var all []measurement
	for _, size := range []int{100, 1000, 10000} {
		all = append(all, bench(size)...)
	}
	out := json.NewEncoder(os.Stdout)
	out.SetIndent("", "  ")
	check(out.Encode(map[string]any{"go": runtime.Version(), "os": runtime.GOOS, "arch": runtime.GOARCH, "cpus": runtime.NumCPU(), "results": all}))
}
