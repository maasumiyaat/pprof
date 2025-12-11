# Benchmark Profiling Commands

## Running Benchmarks

### Basic Benchmark
```bash
# Run all benchmarks
go test -bench=.

# Run specific benchmark
go test -bench=BenchmarkCPUIntensive

# Run with pattern matching
go test -bench=String
```

### Benchmark with Memory Stats
```bash
# Show memory allocations
go test -bench=. -benchmem

# Output:
# BenchmarkMemoryAllocation-8    100   10234567 ns/op   1048576 B/op   1 allocs/op
#                                 │           │              │            │
#                          iterations    time/op      bytes/op    allocs/op
```

## Profiling Benchmarks

### CPU Profile
```bash
# Generate CPU profile
go test -bench=. -cpuprofile=cpu.prof

# Analyze
go tool pprof cpu.prof
```

### Memory Profile
```bash
# Generate memory profile
go test -bench=. -memprofile=mem.prof

# Analyze
go tool pprof mem.prof
```

### Block Profile
```bash
# Generate block profile
go test -bench=. -blockprofile=block.prof

# Analyze
go tool pprof block.prof
```

### Mutex Profile
```bash
# Generate mutex profile
go test -bench=. -mutexprofile=mutex.prof

# Analyze
go tool pprof mutex.prof
```

### Combined Profiling
```bash
# All profiles at once
go test -bench=. -benchmem \
  -cpuprofile=cpu.prof \
  -memprofile=mem.prof \
  -blockprofile=block.prof
```

## Comparing Benchmarks

### Before and After Comparison
```bash
# Run baseline
go test -bench=. > old.txt

# Make changes, then run again
go test -bench=. > new.txt

# Compare with benchcmp (install: go install golang.org/x/tools/cmd/benchcmp@latest)
benchcmp old.txt new.txt
```

### Using benchstat (better alternative)
```bash
# Install
go install golang.org/x/perf/cmd/benchstat@latest

# Run multiple times for statistical significance
go test -bench=. -count=10 > old.txt
# Make changes
go test -bench=. -count=10 > new.txt

# Compare with confidence intervals
benchstat old.txt new.txt
```

## Advanced Benchmark Options

### Control Benchmark Duration
```bash
# Run for specific time
go test -bench=. -benchtime=10s

# Run for specific iterations
go test -bench=. -benchtime=1000x
```

### Run in Parallel
```bash
# Some benchmarks support parallel execution
go test -bench=. -cpu=1,2,4,8
```

### Verbose Output
```bash
go test -bench=. -v
```

## Analyzing Profiles

### CPU Profile Analysis
```bash
go tool pprof cpu.prof

# In pprof:
(pprof) top10              # Top 10 functions
(pprof) list <function>    # Source code with timing
(pprof) web                # Visual graph
```

### Memory Profile Analysis
```bash
go tool pprof mem.prof

# Different views:
(pprof) top -cum                    # By cumulative
(pprof) list <function>             # Source with allocations

# Change what to show:
(pprof) sample_index=alloc_space    # Total allocated
(pprof) sample_index=inuse_space    # Currently in use
(pprof) top
```

## Real Example Workflow

### 1. Initial Benchmark
```bash
# Save the benchmark file as main_test.go
go test -bench=. -benchmem

# Expected output:
# BenchmarkCPUIntensive-8            50  23456789 ns/op        0 B/op  0 allocs/op
# BenchmarkMemoryAllocation-8       100  11234567 ns/op  1048576 B/op  1 allocs/op
# BenchmarkStringConcatBad-8       1000   1234567 ns/op   503992 B/op  999 allocs/op
# BenchmarkStringConcatGood-8     10000    123456 ns/op    16384 B/op    9 allocs/op
```

### 2. Profile CPU
```bash
go test -bench=BenchmarkCPUIntensive -cpuprofile=cpu.prof
go tool pprof -http=:8080 cpu.prof
```

### 3. Profile Memory
```bash
go test -bench=BenchmarkStringConcatBad -memprofile=mem.prof
go tool pprof mem.prof

# In pprof:
(pprof) top
(pprof) list BenchmarkStringConcatBad
```

### 4. Compare Implementations
```bash
# Compare string concatenation methods
go test -bench=StringConcat -benchmem

# You'll see:
# BenchmarkStringConcatBad-8   1000  1234567 ns/op  503992 B/op  999 allocs/op
# BenchmarkStringConcatGood-8 10000   123456 ns/op   16384 B/op    9 allocs/op
#
# Good is ~10x faster and uses ~30x less memory!
```

## Reading Benchmark Output

### Understanding Results
```
BenchmarkCPUIntensive-8    100    10234567 ns/op    0 B/op    0 allocs/op
         │                  │          │            │          │
    benchmark name      iterations  time/op    bytes/op   allocs/op
                             │
                    (higher is better for reporting)
```

- **ns/op**: Nanoseconds per operation (lower is better)
- **B/op**: Bytes allocated per operation (lower is better)
- **allocs/op**: Allocations per operation (lower is better)

### Interpreting Changes
```
benchmark                old ns/op    new ns/op    delta
BenchmarkCPU-8           100          80           -20.00%
BenchmarkMemory-8        1000         800          -20.00%

benchmark                old allocs   new allocs   delta
BenchmarkMemory-8        10           5            -50.00%

benchmark                old bytes    new bytes    delta
BenchmarkMemory-8        1024         512          -50.00%
```

## Tips for Effective Benchmarking

### 1. Warm Up
```go
func BenchmarkExample(b *testing.B) {
    // Setup
    data := prepareData()
    
    b.ResetTimer() // Reset timer after setup
    
    for i := 0; i < b.N; i++ {
        doWork(data)
    }
}
```

### 2. Prevent Compiler Optimizations
```go
var result int // Package-level variable

func BenchmarkExample(b *testing.B) {
    var r int
    for i := 0; i < b.N; i++ {
        r = expensiveCalculation()
    }
    result = r // Prevent dead code elimination
}
```

### 3. Benchmark Table-Driven
```go
func BenchmarkSizes(b *testing.B) {
    sizes := []int{10, 100, 1000, 10000}
    for _, size := range sizes {
        b.Run(fmt.Sprintf("size=%d", size), func(b *testing.B) {
            for i := 0; i < b.N; i++ {
                data := make([]byte, size)
                _ = data
            }
        })
    }
}
```

## Quick Reference

```bash
# Basic commands
go test -bench=.                              # Run all benchmarks
go test -bench=. -benchmem                    # With memory stats
go test -bench=BenchmarkName                  # Specific benchmark
go test -bench=. -benchtime=10s               # Run for 10 seconds

# Profiling
go test -bench=. -cpuprofile=cpu.prof         # CPU profile
go test -bench=. -memprofile=mem.prof         # Memory profile
go test -bench=. -blockprofile=block.prof     # Block profile

# Analysis
go tool pprof cpu.prof                        # Interactive
go tool pprof -http=:8080 cpu.prof            # Web UI
go tool pprof -top cpu.prof                   # Quick top view

# Comparison
go test -bench=. -count=10 > results.txt      # Statistical sampling
benchstat old.txt new.txt                     # Compare results
```