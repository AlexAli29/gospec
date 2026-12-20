# Initial performance budgets

Reference machine — Linux amd64, Go 1.27.4, 12 logical CPUs, 31 GiB RAM.
Run without concurrent CI jobs. The Go build cache may be populated. Cold means
the first analysis of a fresh source tree, warm repeats it in process. Mutation
changes one field type. All three must produce exactly the expected operation
count. Cold and warm output must match byte for byte. Mutation must change it.

|Routes|Wall time per build|Peak process RSS|
|---|---|---|
|100|5 s|1 GiB|
|1000|12 s|2 GiB|
|10000|60 s|4 GiB|

These initial ceilings are safety checks. They are not statistical evidence
of a performance improvement.

## Reproduction

Use the five-sample command in [testing.md](testing.md) with a warm Go build cache and no concurrent matrix runs. The [measurements](../reports/bench-samples.json) include raw samples, a median and median absolute deviation for every size and stage.

To inspect allocations and CPU cost separately, run the following on Linux from the repository root. It uses a private copy of the same scale driver. Each iteration verifies all three states of a 10,000-operation API. The profiler itself adds overhead. Compare wall times using the uninstrumented samples.

```bash
#!/usr/bin/env bash
set -euo pipefail
export GOMAXPROCS=4 GOPROXY=off
mkdir -p .work/scale-profile
cp cmd/scale/main.go .work/scale-profile/
cat >.work/scale-profile/scale_test.go <<'GO'
package main

import "testing"

func BenchmarkScale(b *testing.B) {
 for b.Loop() {
  result := bench(10000)
  if len(result) != 3 { b.Fatal(result) }
 }
}
GO
gofmt -w .work/scale-profile/scale_test.go
go test -run='^$' -bench='^BenchmarkScale$' -benchtime=1x -benchmem -o .work/scale-profile/bench.test -cpuprofile=.work/scale-profile/cpu.prof -memprofile=.work/scale-profile/heap.prof ./.work/scale-profile
go tool pprof -top -nodecount=15 .work/scale-profile/bench.test .work/scale-profile/cpu.prof >reports/scale-cpu.txt
go tool pprof -top -alloc_space -nodecount=15 .work/scale-profile/bench.test .work/scale-profile/heap.prof >reports/scale-alloc.txt
```
