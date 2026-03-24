FROM golang:1.25-alpine AS builder
ENV GOTOOLCHAIN=auto

WORKDIR /app

COPY journal_service/go.mod journal_service/go.sum ./journal_service/
COPY rate_service/go.mod rate_service/go.sum ./rate_service/
COPY pkg/security/ ./pkg/security/

WORKDIR /app/journal_service
RUN go mod download

WORKDIR /app
COPY rate_service/ ./rate_service/
COPY journal_service/ ./journal_service/

WORKDIR /app/journal_service
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/server

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /app/journal_service/server .
COPY --from=builder /app/journal_service/configs/config.yaml ./configs/config.yaml

EXPOSE 8081
EXPOSE 50052

CMD ["./server"]
