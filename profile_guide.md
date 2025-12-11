# Go Profiling Script Usage Guide

This guide explains how to use the `profile.sh` script to stress-test and profile your Go server, and how to analyze the results with pprof and Graphviz.

---

## 1. What Does `profile.sh` Do?

- Starts your Go server in the background.
- Begins CPU profiling for 30 seconds.
- Generates heavy load on CPU, memory, and goroutine endpoints during profiling.
- Collects heap and goroutine profiles after profiling.
- Analyzes profiles using `go tool pprof`.
- Stops the server when done.

---

## 2. How to Use the Script

1. **Make the script executable:**
   ```bash
   chmod +x profile.sh
   ```
2. **Run the script:**
   ```bash
   ./profile.sh
   ```

---

## 3. What Are `.prof` Files?

- `cpu.prof`: CPU usage samples (which functions use the most CPU).
- `heap.prof`: Memory allocation samples (which functions allocate the most memory).
- `goroutine.prof`: Goroutine state samples (shows leaks, blocking, etc.).
- These are binary files for analysis, not for direct reading.

You can safely delete them after analysis. To analyze again, re-run the script.

---

## 4. How to Analyze Profiles

### Interactive Mode

```bash
go tool pprof cpu.prof
go tool pprof heap.prof
go tool pprof goroutine.prof
```

Inside pprof, use commands like:
- `top` or `top10` — Show top functions by usage.
- `list <function>` — Show annotated source.
- `web` — Generate a call graph (requires Graphviz).
- `help` — List all commands.

### Web UI (Graphviz Required)

1. **Install Graphviz (macOS):**
   ```bash
   brew install graphviz
   ```
2. **Start the pprof web UI:**
   ```bash
   go tool pprof -http=:8081 cpu.prof
   ```
   - Open http://localhost:8081 in your browser.
   - Explore flame graphs, call graphs, and tables.

Repeat for other profiles as needed.

---

## 5. What to Look For

- **CPU Profile:** Find bottlenecks in your code (functions using most CPU).
- **Heap Profile:** See which functions allocate the most memory.
- **Goroutine Profile:** Detect goroutine leaks and blocking.

---

## 6. Tips

- Always generate load during profiling for meaningful results.
- Use the web UI for visual analysis.
- Delete `.prof` files when done—they are temporary.

---

## 7. Troubleshooting

- If profiles are empty, ensure you generate load during profiling.
- If `web` command fails, check that Graphviz is installed.
- If you need more detailed analysis, use `list <function>` and `web` in pprof.

---

**For more details, see the script and comments, or ask your team lead!**
