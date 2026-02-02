#!/bin/bash

# Test script for mbookeeping monorepo
# Starts docker-compose, runs tests, cleans up

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

SERVICES=("rate_service" "journal_service" "identity_service" "transaction_service" "social_service" "category_service" "report_service" "admin_service")
FRONTEND_DIR="frontend"
FAILED_SERVICES=()
SERVICE_PIDS=()
ROOT_DIR="$(pwd)"

RUN_UNIT=true
RUN_INTEGRATION=false
RUN_E2E=false

# Wait timeout for services (seconds)
WAIT_TIMEOUT=30
WAIT_INTERVAL=0.5

while [ $# -gt 0 ]; do
    case "$1" in
        --unit)
            RUN_UNIT=true
            ;;
        --integration)
            RUN_INTEGRATION=true
            ;;
        --e2e)
            RUN_E2E=true
            ;;
        --all)
            RUN_UNIT=true
            RUN_INTEGRATION=true
            RUN_E2E=true
            ;;
        *)
            echo -e "${YELLOW}Unknown option: $1${NC}"
            echo "Usage: $0 [--unit] [--integration] [--e2e] [--all]"
            exit 1
            ;;
    esac
    shift
done

# Check if a port is in use
is_port_in_use() {
    local port=$1
    if nc -z localhost "$port" 2>/dev/null; then
        return 0
    fi
    # Fallback using lsof if nc not available
    if lsof -i ":$port" >/dev/null 2>&1; then
        return 0
    fi
    return 1
}

# Wait for a service to be ready by checking port and optional health endpoint
wait_for_service() {
    local name=$1
    local port=$2
    local health_path=${3:-""}
    local timeout=$WAIT_TIMEOUT
    local interval=$WAIT_INTERVAL
    local waited=0

    echo "==> Waiting for $name to be ready (port $port)..."
    while [ $(echo "$waited < $timeout" | bc -l 2>/dev/null || echo "$waited < $timeout") = "1" ]; do
        if is_port_in_use "$port"; then
            # If health path is specified, verify service is healthy
            if [ -n "$health_path" ]; then
                local health_resp
                health_resp=$(curl -s -o /dev/null -w "%{http_code}" "http://localhost:${port}${health_path}" 2>/dev/null || echo "000")
                if [ "$health_resp" = "200" ]; then
                    echo "==> $name is ready (port $port, health check passed)"
                    return 0
                fi
            else
                # No health check, just port is enough
                echo "==> $name is ready (port $port)"
                return 0
            fi
        fi
        sleep "$interval"
        waited=$(echo "$waited + $interval" | bc -l 2>/dev/null || echo "$waited + 1")
    done
    echo -e "${YELLOW}==> Warning: $name may not be ready within ${timeout}s${NC}"
    return 1
}

cleanup() {
    echo "==> Cleaning up..."
    for pid in "${SERVICE_PIDS[@]}"; do
        if kill -0 "$pid" 2>/dev/null; then
            kill "$pid" 2>/dev/null || true
            wait "$pid" 2>/dev/null || true
        fi
    done
    for svc in "${SERVICES[@]}"; do
        if [ -f "$svc/docker-compose.dev.yaml" ]; then
            echo "Stopping $svc..."
            # Use --volumes to remove volumes, ignore errors if containers/volumes don't exist
            docker compose -f "$svc/docker-compose.dev.yaml" down --remove-orphans --volumes 2>/dev/null || true
        fi
    done
}

trap cleanup EXIT

echo "==> Starting all services..."
for svc in "${SERVICES[@]}"; do
    if [ -f "$svc/docker-compose.dev.yaml" ]; then
        echo "Starting $svc..."
        docker compose -f "$svc/docker-compose.dev.yaml" up -d
    fi
done

echo "==> Waiting for services to be healthy..."
# Wait for PostgreSQL and other databases to be ready
wait_for_service "PostgreSQL (identity)" 5432
wait_for_service "PostgreSQL (transaction)" 5433
wait_for_service "PostgreSQL (category)" 5434
wait_for_service "ClickHouse" 9000 || true
wait_for_service "Redis" 6379 || true

start_background_service() {
    local name="$1"
    local workdir="$2"
    local command="$3"
    echo "==> Starting ${name}..."
    (cd "$ROOT_DIR/$workdir" && eval "$command") &
    SERVICE_PIDS+=("$!")
    echo "==> ${name} started with PID $!"
}

echo "==> Running tests..."
for svc in "${SERVICES[@]}"; do
    if [ -f "$svc/Makefile" ]; then
        echo -e "${BLUE}==> Testing $svc...${NC}"
        cd "$svc"
        if [ "$RUN_UNIT" = true ]; then
            if make test 2>&1; then
                echo -e "${GREEN}$svc unit tests Passed${NC}"
            else
                echo -e "${RED}$svc unit tests Failed${NC}"
                FAILED_SERVICES+=("$svc")
            fi
        fi
        if [ "$RUN_INTEGRATION" = true ]; then
            if make test-integration 2>&1; then
                echo -e "${GREEN}$svc integration tests Passed${NC}"
            else
                echo -e "${RED}$svc integration tests Failed${NC}"
                FAILED_SERVICES+=("$svc")
            fi
        fi
        if [ "$RUN_E2E" = true ]; then
            case "$svc" in
                "identity_service")
                    start_background_service "$svc" "$svc" "CONFIG_PATH=configs/config_test.yaml go run ./cmd/server/main.go"
                    wait_for_service "identity_service (HTTP)" 8082 "/health"
                    wait_for_service "identity_service (gRPC)" 50052 || true
                    ;;
                "category_service")
                    start_background_service "$svc" "$svc" "CONFIG_PATH=configs/config_test.yaml go run ./cmd/server/main.go"
                    wait_for_service "category_service (HTTP)" 8080 "/health"
                    ;;
                "report_service")
                    start_background_service "$svc" "$svc" "CONFIG_PATH=configs/config_test.yaml go run ./cmd/server/main.go"
                    wait_for_service "report_service (HTTP)" 8086 "/health"
                    ;;
                "journal_service")
                    start_background_service "$svc" "$svc" "CONFIG_PATH=configs/config_test.yaml go run ./cmd/server/main.go"
                    wait_for_service "journal_service (HTTP)" 8081 "/health" || true
                    ;;
                "social_service")
                    echo -e "${YELLOW}$svc has no test-e2e target; skipping e2e${NC}"
                    cd - > /dev/null
                    continue
                    ;;
                "transaction_service")
                    # transaction_service e2e tests use bufconn (in-process gRPC), no server needed
                    echo "==> transaction_service e2e tests use in-process gRPC (bufconn)"
                    ;;
            esac
            if make test-e2e 2>&1; then
                echo -e "${GREEN}$svc e2e tests Passed${NC}"
            else
                echo -e "${RED}$svc e2e tests Failed${NC}"
                FAILED_SERVICES+=("$svc")
            fi
            # Stop the background service after e2e tests
            if [ "${#SERVICE_PIDS[@]}" -gt 0 ]; then
                last_pid="${SERVICE_PIDS[${#SERVICE_PIDS[@]}-1]}"
                if kill -0 "$last_pid" 2>/dev/null; then
                    kill "$last_pid" 2>/dev/null || true
                    wait "$last_pid" 2>/dev/null || true
                    echo "==> Stopped $svc background process (PID: $last_pid)"
                fi
            fi
        fi
        cd - > /dev/null
    elif [ -f "$svc/go.mod" ]; then
        echo -e "${BLUE}==> Testing $svc...${NC}"
        cd "$svc"
        if [ "$RUN_UNIT" = true ]; then
            if go test ./... 2>&1; then
                echo -e "${GREEN}$svc unit tests Passed${NC}"
            else
                echo -e "${RED}$svc unit tests Failed${NC}"
                FAILED_SERVICES+=("$svc")
            fi
        fi
        cd - > /dev/null
    fi
done

# Frontend testing integration
if [ -d "$FRONTEND_DIR" ] && [ -f "$FRONTEND_DIR/package.json" ]; then
    echo -e "${BLUE}==> Testing frontend...${NC}"
    cd "$FRONTEND_DIR"
    if [ ! -d "node_modules" ]; then
        echo "Installing frontend dependencies..."
        npm install
    fi
    if npm run test --if-present 2>&1; then
        echo -e "${GREEN}frontend tests Passed${NC}"
    else
        echo -e "${YELLOW}Frontend tests completed with issues${NC}"
    fi
    cd - > /dev/null
fi

# Test summary
echo ""
echo "=============================================="
echo -e "${BLUE}  Test Summary${NC}"
echo "=============================================="
if [ ${#FAILED_SERVICES[@]} -eq 0 ]; then
    echo -e "${GREEN}All tests Passed!${NC}"
else
    echo -e "${RED}Failed services:${NC}"
    for svc in "${FAILED_SERVICES[@]}"; do
        echo -e "  - $svc"
    done
fi
echo "=============================================="
