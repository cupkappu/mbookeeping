FROM golang:1.25-alpine AS builder
ENV GOTOOLCHAIN=auto

WORKDIR /app

COPY rate_service/go.mod rate_service/go.sum ./rate_service/
COPY pkg/security/ ./pkg/security/

WORKDIR /app/rate_service
RUN go mod download

COPY rate_service/ ./

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o server ./cmd/server

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /app/rate_service/server .
COPY --from=builder /app/rate_service/configs ./configs

EXPOSE 8080
EXPOSE 50051

CMD ["./server"]
