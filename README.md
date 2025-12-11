# Go Profiling Demo Service

A simple Go HTTP service for demonstrating CPU, memory, and goroutine profiling using Go's built-in pprof tools. Includes endpoints for generating load and leaks, and instructions for profiling and benchmarking.

---

## Endpoints

- `/cpu` — CPU intensive task
- `/memory` — Memory intensive task
- `/leak` — Create goroutine leaks
- `/stats` — Show runtime stats
- `/debug/pprof/` — pprof index (for profiling)
- `/debug/pprof/heap` — Memory profile
- `/debug/pprof/goroutine` — Goroutine profile
- `/debug/pprof/profile` — CPU profile (default 30s)

---

## Getting Started

### 1. Run the Service

```bash
go run main.go
# Or build and run
go build -o profiling-demo main.go
./profiling-demo
```

Service runs on port `8980`.

---

## Generating Load

Open a new terminal and run:

```bash
# CPU intensive requests
for i in {1..100}; do curl http://localhost:8980/cpu & done

# Memory intensive requests
for i in {1..50}; do curl http://localhost:8980/memory & done

# Create goroutine leaks
for i in {1..20}; do curl http://localhost:8980/leak & done
```

---

## Profiling Commands

### CPU Profiling

```bash
go tool pprof "http://localhost:8980/debug/pprof/profile?seconds=30"
```
While profiling, generate load as above for meaningful results.

Save profile to file:
```bash
curl "http://localhost:8980/debug/pprof/profile?seconds=30" > cpu.prof
go tool pprof cpu.prof
```

### Memory Profiling

```bash
go tool pprof "http://localhost:8980/debug/pprof/heap"
curl "http://localhost:8980/debug/pprof/heap" > heap.prof
go tool pprof heap.prof
```

### Goroutine Profiling

```bash
go tool pprof "http://localhost:8980/debug/pprof/goroutine"
curl "http://localhost:8980/debug/pprof/goroutine" > goroutine.prof
go tool pprof goroutine.prof
```

---

## Visual Analysis (Flame Graphs)

Install Graphviz:
```bash
brew install graphviz
```

Start pprof web UI:
```bash
go tool pprof -http=:8081 cpu.prof
```
Open http://localhost:8081 in your browser for interactive graphs.

---

## Benchmarking & Profiling

1. Create `main_test.go` and add benchmark functions:
```go
func BenchmarkCPUIntensiveTask(b *testing.B) {
    for i := 0; i < b.N; i++ {
        cpuIntensiveTask(1e7)
    }
}

func BenchmarkMemoryIntensiveTask(b *testing.B) {
    for i := 0; i < b.N; i++ {
        memoryIntensiveTask()
    }
}
```

2. Run benchmarks:
```bash
go test -bench=.
```

3. Profile benchmarks:
```bash
go test -bench=. -cpuprofile=cpu.prof -memprofile=mem.prof
```

---

## Analyzing Profiles

- Interactive mode:
  ```bash
  go tool pprof cpu.prof
  go tool pprof heap.prof
  go tool pprof goroutine.prof
  ```
- Web UI:
  ```bash
  go tool pprof -http=:8081 cpu.prof
  ```
- Useful pprof commands:
  - `top`, `top10`, `top -cum` — Top functions
  - `list <function>` — Annotated source
  - `web` — Visual graph (requires Graphviz)
  - `help` — List commands

---

## Tips & Troubleshooting

- Always generate load during profiling for meaningful results.
- Delete `.prof` files when done—they are temporary.
- If `web` fails, check that Graphviz is installed.
- For benchmarking, ensure you have benchmark functions in a `*_test.go` file.

---

## License
MIT
