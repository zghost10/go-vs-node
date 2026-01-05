#!/bin/bash

# Benchmark Script for NestJS vs Gin Comparison
# Usage: ./run_benchmarks.sh

set -e

RESULTS_DIR="../results"
TIMESTAMP=$(date +%Y%m%d_%H%M%S)
RESULT_FILE="$RESULTS_DIR/benchmark_$TIMESTAMP.md"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}=== Node.js (NestJS) vs Go (Gin) Benchmark ===${NC}"
echo ""

# Check if APIs are running
check_api() {
    local name=$1
    local url=$2
    if curl -s "$url" > /dev/null 2>&1; then
        echo -e "${GREEN}✓ $name is running${NC}"
        return 0
    else
        echo -e "${RED}✗ $name is NOT running at $url${NC}"
        return 1
    fi
}

echo "Checking APIs..."
NESTJS_RUNNING=false
GIN_RUNNING=false

if check_api "NestJS" "http://localhost:3000/health"; then
    NESTJS_RUNNING=true
fi

if check_api "Gin" "http://localhost:8080/health"; then
    GIN_RUNNING=true
fi

if [ "$NESTJS_RUNNING" = false ] || [ "$GIN_RUNNING" = false ]; then
    echo ""
    echo -e "${YELLOW}Please start both APIs before running benchmarks:${NC}"
    echo "  NestJS: cd nestjs-api && npm run start:dev"
    echo "  Gin:    cd gin-api && ./gin-api"
    exit 1
fi

echo ""

# Get initial memory stats
echo "Getting initial memory stats..."
echo ""
echo "NestJS Memory (startup):"
curl -s http://localhost:3000/stats | jq .
NESTJS_STARTUP_MEM=$(curl -s http://localhost:3000/stats | jq -r '.heapUsed')

echo ""
echo "Gin Memory (startup):"
curl -s http://localhost:8080/stats | jq .
GIN_STARTUP_MEM=$(curl -s http://localhost:8080/stats | jq -r '.heapUsed')

# Initialize results file
mkdir -p "$RESULTS_DIR"
cat > "$RESULT_FILE" << EOF
# Benchmark Results - $TIMESTAMP

## System Info
- Node.js: $(node --version)
- Go: $(go version | awk '{print $3}')
- CPU: $(sysctl -n machdep.cpu.brand_string 2>/dev/null || echo "Unknown")
- Cores: $(sysctl -n hw.ncpu 2>/dev/null || echo "Unknown")

## Memory at Startup
| Framework | Heap Used (MB) |
|-----------|----------------|
| NestJS    | $NESTJS_STARTUP_MEM |
| Gin       | $GIN_STARTUP_MEM |

---

EOF

# Benchmark function
run_benchmark() {
    local name=$1
    local endpoint=$2
    local threads=$3
    local connections=$4
    local duration=$5
    
    echo -e "${YELLOW}Testing: $name${NC}"
    echo "Endpoint: $endpoint | Threads: $threads | Connections: $connections | Duration: ${duration}s"
    echo ""
    
    echo "### $name" >> "$RESULT_FILE"
    echo "" >> "$RESULT_FILE"
    echo "**Config:** $threads threads, $connections connections, ${duration}s" >> "$RESULT_FILE"
    echo "" >> "$RESULT_FILE"
    
    # NestJS
    echo "NestJS:"
    NESTJS_RESULT=$(wrk -t$threads -c$connections -d${duration}s http://localhost:3000$endpoint 2>&1)
    echo "$NESTJS_RESULT"
    echo ""
    
    NESTJS_RPS=$(echo "$NESTJS_RESULT" | grep "Requests/sec" | awk '{print $2}')
    NESTJS_LAT=$(echo "$NESTJS_RESULT" | grep "Latency" | awk '{print $2}')
    
    # Gin
    echo "Gin:"
    GIN_RESULT=$(wrk -t$threads -c$connections -d${duration}s http://localhost:8080$endpoint 2>&1)
    echo "$GIN_RESULT"
    echo ""
    
    GIN_RPS=$(echo "$GIN_RESULT" | grep "Requests/sec" | awk '{print $2}')
    GIN_LAT=$(echo "$GIN_RESULT" | grep "Latency" | awk '{print $2}')
    
    # Write to results
    echo "| Framework | Requests/sec | Avg Latency |" >> "$RESULT_FILE"
    echo "|-----------|--------------|-------------|" >> "$RESULT_FILE"
    echo "| NestJS    | $NESTJS_RPS | $NESTJS_LAT |" >> "$RESULT_FILE"
    echo "| Gin       | $GIN_RPS | $GIN_LAT |" >> "$RESULT_FILE"
    echo "" >> "$RESULT_FILE"
    echo "---" >> "$RESULT_FILE"
    echo "" >> "$RESULT_FILE"
}

# Run benchmarks

echo -e "${GREEN}=== Running Benchmarks ===${NC}"
echo ""

# 1. Health Check (minimal latency)
run_benchmark "Health Check (Minimal Latency)" "/health" 4 100 10

# 2. JSON Serialization
run_benchmark "JSON Serialization (100 objects)" "/json" 4 100 10

# 3. Fibonacci (CPU-intensive)
run_benchmark "Fibonacci (n=30, CPU-intensive)" "/fibonacci/30" 4 50 10

# 4. Bcrypt Hash (CPU-intensive, async)
run_benchmark "Bcrypt Hash (10 rounds)" "/hash/testpassword" 4 50 15

# 5. I/O Simulation
run_benchmark "I/O Delay (10ms simulated)" "/io/delay/10" 4 100 10

# High load tests
echo -e "${GREEN}=== High Load Tests ===${NC}"
echo ""

run_benchmark "Health Check (High Load)" "/health" 8 500 15
run_benchmark "JSON Serialization (High Load)" "/json" 8 500 15

# Get final memory stats
echo -e "${GREEN}=== Final Memory Stats ===${NC}"
echo ""

echo "NestJS Memory (after load):"
curl -s http://localhost:3000/stats | jq .
NESTJS_FINAL_MEM=$(curl -s http://localhost:3000/stats | jq -r '.heapUsed')

echo ""
echo "Gin Memory (after load):"
curl -s http://localhost:8080/stats | jq .
GIN_FINAL_MEM=$(curl -s http://localhost:8080/stats | jq -r '.heapUsed')

# Write memory comparison
cat >> "$RESULT_FILE" << EOF
## Memory After Load Tests
| Framework | Heap Used (MB) | Increase |
|-----------|----------------|----------|
| NestJS    | $NESTJS_FINAL_MEM | +$((NESTJS_FINAL_MEM - NESTJS_STARTUP_MEM)) |
| Gin       | $GIN_FINAL_MEM | +$((GIN_FINAL_MEM - GIN_STARTUP_MEM)) |

---

## Summary

Results saved to: $RESULT_FILE
EOF

echo ""
echo -e "${GREEN}=== Benchmark Complete ===${NC}"
echo "Results saved to: $RESULT_FILE"
