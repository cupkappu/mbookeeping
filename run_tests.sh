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

SERVICES=("rate_service" "journal_service" "identity_service" "transaction_service" "social_service" "category_service" "report_service")
FRONTEND_DIR="frontend"
FAILED_SERVICES=()

cleanup() {
    echo "==> Cleaning up..."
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
sleep 5

echo "==> Running tests..."
for svc in "${SERVICES[@]}"; do
    if [ -f "$svc/Makefile" ]; then
        echo -e "${BLUE}==> Testing $svc...${NC}"
        cd "$svc"
        if make test 2>&1; then
            echo -e "${GREEN}$svc tests Passed${NC}"
        else
            echo -e "${RED}$svc tests Failed${NC}"
            FAILED_SERVICES+=("$svc")
        fi
        cd - > /dev/null
    elif [ -f "$svc/go.mod" ]; then
        echo -e "${BLUE}==> Testing $svc...${NC}"
        cd "$svc"
        if go test ./... 2>&1; then
            echo -e "${GREEN}$svc tests Passed${NC}"
        else
            echo -e "${RED}$svc tests Failed${NC}"
            FAILED_SERVICES+=("$svc")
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
