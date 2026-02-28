FROM golang:1.25-alpine AS builder
ENV GOTOOLCHAIN=auto

WORKDIR /app

# Copy all service modules first for dependencies
# Create journal_service directory for go mod
COPY journal_service/go.mod journal_service/go.sum ./journal_service/
# Copy rate_service for replace directive
COPY rate_service/go.mod rate_service/go.sum ./

# Download dependencies
RUN cd /app && go mod download

# Copy source code
COPY rate_service/ ./rate_service/
COPY journal_service/ ./

RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/server

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /app/server .
COPY --from=builder /app/configs/config.yaml ./configs/config.yaml

EXPOSE 8081
EXPOSE 50052

CMD ["./server"]
