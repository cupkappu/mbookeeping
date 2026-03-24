#!/bin/bash

# Test script for mbookeeping monorepo.
# Runs unit tests without booting service dependencies and starts docker-compose
# dependencies one service at a time for integration/E2E targets.

set -euo pipefail

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

SERVICES=("rate_service" "journal_service" "identity_service" "transaction_service" "social_service" "category_service" "report_service" "admin_service")
FRONTEND_DIR="frontend"
FAILED_TARGETS=()
CURRENT_SERVICE_PID=""
CURRENT_COMPOSE_SERVICE=""
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

RUN_UNIT=true
RUN_INTEGRATION=false
RUN_E2E=false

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

is_port_in_use() {
    local port=$1
    if nc -z localhost "$port" 2>/dev/null; then
        return 0
    fi
    if lsof -i ":$port" >/dev/null 2>&1; then
        return 0
    fi
    return 1
}

wait_for_service() {
    local name=$1
    local port=$2
    local health_path=${3:-""}
    local timeout=$WAIT_TIMEOUT
    local interval=$WAIT_INTERVAL
    local waited=0

    echo "==> Waiting for $name to be ready (port $port)..."
    while [ "$(echo "$waited < $timeout" | bc -l 2>/dev/null || echo "$waited < $timeout")" = "1" ]; do
        if is_port_in_use "$port"; then
            if [ -n "$health_path" ]; then
                local health_resp
                health_resp=$(curl -s -o /dev/null -w "%{http_code}" "http://localhost:${port}${health_path}" 2>/dev/null || echo "000")
                if [ "$health_resp" = "200" ]; then
                    echo "==> $name is ready (port $port, health check passed)"
                    return 0
                fi
            else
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

record_failure() {
    local svc="$1"
    local stage="$2"
    FAILED_TARGETS+=("$svc ($stage)")
}

make_target_exists() {
    local svc="$1"
    local target="$2"
    grep -Eq "^${target}:" "$ROOT_DIR/$svc/Makefile"
}

start_background_service() {
    local name="$1"
    local workdir="$2"
    local command="$3"

    stop_background_service

    echo "==> Starting ${name}..."
    (cd "$ROOT_DIR/$workdir" && eval "$command") &
    CURRENT_SERVICE_PID="$!"
    echo "==> ${name} started with PID $CURRENT_SERVICE_PID"
}

stop_background_service() {
    if [ -n "$CURRENT_SERVICE_PID" ] && kill -0 "$CURRENT_SERVICE_PID" 2>/dev/null; then
        kill "$CURRENT_SERVICE_PID" 2>/dev/null || true
        wait "$CURRENT_SERVICE_PID" 2>/dev/null || true
        echo "==> Stopped background process (PID: $CURRENT_SERVICE_PID)"
    fi
    CURRENT_SERVICE_PID=""
}

wait_for_dependencies() {
    local svc="$1"

    case "$svc" in
        "rate_service")
            wait_for_service "Redis" 6379 || true
            ;;
        "journal_service")
            wait_for_service "ClickHouse (TCP)" 9000 || true
            wait_for_service "ClickHouse (HTTP)" 8123 || true
            ;;
        "identity_service")
            wait_for_service "PostgreSQL (identity)" 5432 || true
            ;;
        "transaction_service")
            wait_for_service "PostgreSQL (transaction)" 5433 || true
            ;;
        "category_service")
            wait_for_service "PostgreSQL (category)" 5434 || true
            ;;
        "report_service")
            wait_for_service "PostgreSQL (report)" 5435 || true
            ;;
        "social_service"|"admin_service")
            wait_for_service "PostgreSQL (${svc})" 5437 || true
            ;;
    esac
}

start_service_dependencies() {
    local svc="$1"
    local compose_file="$ROOT_DIR/$svc/docker-compose.dev.yaml"

    stop_service_dependencies

    if [ ! -f "$compose_file" ]; then
        return 0
    fi

    echo "==> Starting dependencies for $svc..."
    docker compose -f "$compose_file" up -d
    CURRENT_COMPOSE_SERVICE="$svc"
    wait_for_dependencies "$svc"
}

stop_service_dependencies() {
    if [ -z "$CURRENT_COMPOSE_SERVICE" ]; then
        return 0
    fi

    local compose_file="$ROOT_DIR/$CURRENT_COMPOSE_SERVICE/docker-compose.dev.yaml"
    if [ -f "$compose_file" ]; then
        echo "Stopping dependencies for $CURRENT_COMPOSE_SERVICE..."
        docker compose -f "$compose_file" down --remove-orphans --volumes 2>/dev/null || true
    fi
    CURRENT_COMPOSE_SERVICE=""
}

cleanup() {
    echo "==> Cleaning up..."
    stop_background_service
    stop_service_dependencies
}

trap cleanup EXIT

echo "==> Running tests..."
for svc in "${SERVICES[@]}"; do
    if [ -f "$ROOT_DIR/$svc/Makefile" ]; then
        echo -e "${BLUE}==> Testing $svc...${NC}"
        pushd "$ROOT_DIR/$svc" >/dev/null

        if [ "$RUN_UNIT" = true ]; then
            if make test 2>&1; then
                echo -e "${GREEN}$svc unit tests Passed${NC}"
            else
                echo -e "${RED}$svc unit tests Failed${NC}"
                record_failure "$svc" "unit"
            fi
        fi

        if [ "$RUN_INTEGRATION" = true ] && make_target_exists "$svc" "test-integration"; then
            start_service_dependencies "$svc"
            if make test-integration 2>&1; then
                echo -e "${GREEN}$svc integration tests Passed${NC}"
            else
                echo -e "${RED}$svc integration tests Failed${NC}"
                record_failure "$svc" "integration"
            fi
        elif [ "$RUN_INTEGRATION" = true ]; then
            echo -e "${YELLOW}$svc has no test-integration target; skipping integration${NC}"
        fi

        if [ "$RUN_E2E" = true ]; then
            if make_target_exists "$svc" "test-e2e"; then
                start_service_dependencies "$svc"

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
                    "transaction_service")
                        echo "==> transaction_service e2e tests use in-process gRPC (bufconn)"
                        ;;
                esac

                if make test-e2e 2>&1; then
                    echo -e "${GREEN}$svc e2e tests Passed${NC}"
                else
                    echo -e "${RED}$svc e2e tests Failed${NC}"
                    record_failure "$svc" "e2e"
                fi

                stop_background_service
                stop_service_dependencies
            else
                echo -e "${YELLOW}$svc has no test-e2e target; skipping e2e${NC}"
            fi
        fi

        stop_background_service
        stop_service_dependencies
        popd >/dev/null
    elif [ -f "$ROOT_DIR/$svc/go.mod" ]; then
        echo -e "${BLUE}==> Testing $svc...${NC}"
        pushd "$ROOT_DIR/$svc" >/dev/null
        if [ "$RUN_UNIT" = true ]; then
            if go test ./... 2>&1; then
                echo -e "${GREEN}$svc unit tests Passed${NC}"
            else
                echo -e "${RED}$svc unit tests Failed${NC}"
                record_failure "$svc" "unit"
            fi
        fi
        popd >/dev/null
    fi
done

if [ -d "$ROOT_DIR/$FRONTEND_DIR" ] && [ -f "$ROOT_DIR/$FRONTEND_DIR/package.json" ]; then
    echo -e "${BLUE}==> Testing frontend...${NC}"
    pushd "$ROOT_DIR/$FRONTEND_DIR" >/dev/null
    if [ ! -d "node_modules" ]; then
        echo "Installing frontend dependencies..."
        npm install
    fi
    if npm run test --if-present 2>&1; then
        echo -e "${GREEN}frontend tests Passed${NC}"
    else
        echo -e "${YELLOW}Frontend tests completed with issues${NC}"
        record_failure "frontend" "unit"
    fi
    popd >/dev/null
fi

echo ""
echo "=============================================="
echo -e "${BLUE}  Test Summary${NC}"
echo "=============================================="
if [ ${#FAILED_TARGETS[@]} -eq 0 ]; then
    echo -e "${GREEN}All tests Passed!${NC}"
else
    echo -e "${RED}Failed targets:${NC}"
    for svc in "${FAILED_TARGETS[@]}"; do
        echo -e "  - $svc"
    done
    echo "=============================================="
    exit 1
fi
echo "=============================================="
