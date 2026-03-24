FROM golang:1.25-alpine AS builder
ENV GOTOOLCHAIN=auto

WORKDIR /app

COPY transaction_service/go.mod transaction_service/go.sum ./transaction_service/
COPY journal_service/go.mod journal_service/go.sum ./journal_service/
COPY rate_service/go.mod rate_service/go.sum ./rate_service/
COPY pkg/security/ ./pkg/security/

WORKDIR /app/transaction_service
RUN go mod download

WORKDIR /app
COPY transaction_service/ ./transaction_service/
COPY journal_service/ ./journal_service/
COPY rate_service/ ./rate_service/

WORKDIR /app/transaction_service
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o server ./cmd/server

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /app/transaction_service/server .
COPY --from=builder /app/transaction_service/configs ./configs

EXPOSE 8086
EXPOSE 50053

CMD ["./server"]
