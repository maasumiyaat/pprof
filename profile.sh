#!/bin/bash

# Start the Go server in the background
echo "Starting Go server..."
go build -o profiling-demo main.go
./profiling-demo &
SERVER_PID=$!
sleep 2

echo "Starting CPU profiling (30s)..."
curl -s "http://localhost:8980/debug/pprof/profile?seconds=30" > cpu.prof &
PROFILE_PID=$!
sleep 2

echo "Generating CPU, Memory, and Goroutine leak load during profiling..."
for i in {1..100}; do curl -s http://localhost:8980/cpu & done
for i in {1..50}; do curl -s http://localhost:8980/memory & done
# for i in {1..20}; do curl -s http://localhost:8980/leak & done
wait $PROFILE_PID

echo "Collecting Heap profile..."
curl -s "http://localhost:8980/debug/pprof/heap" > heap.prof

echo "Collecting Goroutine profile..."
curl -s "http://localhost:8980/debug/pprof/goroutine" > goroutine.prof

echo "Analyzing CPU profile..."
go tool pprof -top cpu.prof

echo "Analyzing Heap profile..."
go tool pprof -top heap.prof

echo "Analyzing Goroutine profile..."
go tool pprof -top goroutine.prof

# Optional: kill the server
kill $SERVER_PID
echo "Profiling complete. Server stopped."
