# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is the **transaction_service** — a Go microservice for managing financial transactions in the mbookeeping accounting platform.

## Commands

```bash
# Build the server
go build ./cmd/server

# Run the server
go run ./cmd/server
# Or with custom config:
CONFIG_PATH=/path/to/config.yaml ./server

# Run tests
go test ./...

# Run linter
golangci-lint run ./...
```

## Architecture

The service provides gRPC APIs for transaction management:

- CreateTransaction
- GetTransaction
- ListTransactions
- CompleteTransaction
- CancelTransaction
- GetUserBalance
- CreateExpense
- CreateIncome
- CreateTransfer
- CreateAASplit
- CreateRepayment

## Dependencies

- PostgreSQL for data storage
- journal_service (gRPC :50052) for journal entries
- rate_service (gRPC :50051) for currency conversion
- identity_service (gRPC :50053) for user validation

## Configuration

See `configs/config.yaml` for database and service connection settings.
