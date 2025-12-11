package main

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	_ "net/http/pprof"
	"runtime"
	"time"
)

func cpuIntensiveTask(n int) int {
	result := 0
	for i := range n {
		result += i * i
	}

	return result
}

func cpuHandler(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	result := cpuIntensiveTask(1e7)
	duration := time.Since(start)

	fmt.Fprintf(w, "CPU Task completed: %d (took %v)\n", result, duration)
}

func memoryIntensiveTask() []byte {
	data := make([]byte, 10*1024*1024)
	for i := range data {
		data[i] = byte(rand.Intn(256))
	}
	return data
}

func memoryHandler(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	data := memoryIntensiveTask()
	duration := time.Since(start)

	fmt.Fprintf(w, "Memory Task completed: allocated %d bytes (took %v)\n", len(data), duration)
}

func leakyGoRoutineTask() {
	ch := make(chan int)

	go func() {
		<-ch
	}()
}

func leakHandler(w http.ResponseWriter, r *http.Request) {
	for range 10 {
		leakyGoRoutineTask()
	}

	fmt.Fprintf(w, "Created 10 leaked goroutines. Total goroutines: %d\n", runtime.NumGoroutine())
}

func statsHandler(w http.ResponseWriter, r *http.Request) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	fmt.Fprintf(w, "Memory Stats:\n")
	fmt.Fprintf(w, " Alloc = %v MB\n", m.Alloc/1024/1024)
	fmt.Fprintf(w, " TotalAlloc = %v MB\n", m.TotalAlloc/1024/1024)
	fmt.Fprintf(w, " Sys = %v MB\n", m.Sys/1024/1024)
	fmt.Fprintf(w, " NumGC = %v\n", m.NumGC)
	fmt.Fprintf(w, " Goroutines: %d\n", runtime.NumGoroutine())
}

func main() {
	http.HandleFunc("/cpu", cpuHandler)
	http.HandleFunc("/memory", memoryHandler)
	http.HandleFunc("/leak", leakHandler)
	http.HandleFunc("/stats", statsHandler)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Go Profiling Demo Service\n\n")
		fmt.Fprintf(w, "Endpoints:\n")
		fmt.Fprintf(w, "  /cpu - CPU intensive task\n")
		fmt.Fprintf(w, "  /memory - Memory intensive task\n")
		fmt.Fprintf(w, "  /leak - Create goroutine leaks\n")
		fmt.Fprintf(w, "  /stats - Show runtime stats\n")
		fmt.Fprintf(w, "\nProfiling endpoints (via pprof):\n")
		fmt.Fprintf(w, "  /debug/pprof/ - Index of available profiles\n")
		fmt.Fprintf(w, "  /debug/pprof/heap - Memory profile\n")
		fmt.Fprintf(w, "  /debug/pprof/goroutine - Goroutine profile\n")
		fmt.Fprintf(w, "  /debug/pprof/profile - CPU profile (30s)\n")
	})

	log.Println("Starting profiling server on :8980")
	log.Println("Visit http://localhost:8980/debug/pprof/ for profiling")

	log.Fatal(http.ListenAndServe(":8980", nil))
}
