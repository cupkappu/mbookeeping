#!/bin/bash

# Rate Service E2E Test Runner Script
# This script runs the E2E tests for the Rate Service

set -e

# Configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$SCRIPT_DIR"
CONFIG_PATH="$PROJECT_ROOT/configs/config.yaml"
HTTP_PORT=8081
GRPC_PORT=50051
REDIS_HOST="localhost"
REDIS_PORT=6379

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Functions
log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

check_port() {
    local port=$1
    if lsof -i:$port > /dev/null 2>&1; then
        return 0
    else
        return 1
    fi
}

wait_for_port() {
    local port=$1
    local max_attempts=30
    local attempt=0

    while [ $attempt -lt $max_attempts ]; do
        if check_port $port; then
            return 0
        fi
        sleep 1
        ((attempt++))
    done
    return 1
}

check_redis() {
    if redis-cli -h $REDIS_HOST -p $REDIS_PORT PING > /dev/null 2>&1; then
        return 0
    else
        return 1
    fi
}

# Main execution
main() {
    log_info "Rate Service E2E Test Runner"
    echo "================================"

    # Check if Redis is running
    log_info "Checking Redis connection..."
    if ! check_redis; then
        log_error "Redis is not running. Please start Redis first:"
        echo "  redis-server --daemonize yes"
        exit 1
    fi
    log_info "Redis is running"

    # Check if server is already running
    SERVER_RUNNING=false
    if check_port $HTTP_PORT; then
        log_warn "Server is already running on port $HTTP_PORT"
        SERVER_RUNNING=true
    fi

    # Start server if not running
    SERVER_PID=""
    if [ "$SERVER_RUNNING" = false ]; then
        log_info "Starting Rate Service..."
        CONFIG_PATH=$CONFIG_PATH go run $PROJECT_ROOT/cmd/server &
        SERVER_PID=$!
        log_info "Waiting for server to start..."
        if ! wait_for_port $HTTP_PORT; then
            log_error "Server failed to start within timeout"
            exit 1
        fi
        log_info "Server is running (PID: $SERVER_PID)"
    else
        log_info "Using existing server"
    fi

    # Run tests
    log_info "Running E2E tests..."
    cd $PROJECT_ROOT

    TEST_EXIT=0
    go test -v ./tests/e2e/... || TEST_EXIT=$?

    # Stop server if we started it
    if [ -n "$SERVER_PID" ]; then
        log_info "Stopping server..."
        kill $SERVER_PID 2>/dev/null || true
        wait $SERVER_PID 2>/dev/null || true
    fi

    # Report results
    echo ""
    if [ $TEST_EXIT -eq 0 ]; then
        log_info "All tests passed!"
    else
        log_error "Some tests failed!"
    fi

    exit $TEST_EXIT
}

# Parse arguments
case "${1:-}" in
    --help|-h)
        echo "Usage: $0 [OPTIONS]"
        echo ""
        echo "Options:"
        echo "  --help, -h     Show this help message"
        echo "  --running      Run tests against already running server"
        echo ""
        echo "Environment variables:"
        echo "  CONFIG_PATH    Path to config file (default: ./configs/config.yaml)"
        echo ""
        exit 0
        ;;
    --running)
        log_info "Running tests against already running server..."
        cd $PROJECT_ROOT
        exec go test -v ./tests/e2e/...
        ;;
    *)
        main
        ;;
esac
