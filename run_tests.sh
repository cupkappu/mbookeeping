#!/bin/bash

# Test script for mbookeeping monorepo
# Starts docker-compose, runs tests, cleans up

set -e

SERVICES=("rate_service" "journal_service" "identity_service" "transaction_service" "social_service" "category_service" "report_service")
FRONTEND_SERVICES=("frontend")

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
        echo "Testing $svc..."
        cd "$svc"
        make test 2>&1 || echo "FAILED: $svc"
        cd - > /dev/null
    elif [ -f "$svc/go.mod" ]; then
        echo "Testing $svc..."
        cd "$svc"
        go test ./... 2>&1 || echo "FAILED: $svc"
        cd - > /dev/null
    fi
done

echo "==> All tests completed"
