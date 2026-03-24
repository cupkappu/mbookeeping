FROM golang:1.25-alpine AS builder
ENV GOTOOLCHAIN=auto

WORKDIR /app

COPY identity_service/go.mod identity_service/go.sum ./identity_service/
COPY pkg/security/ ./pkg/security/

WORKDIR /app/identity_service
RUN go mod download

COPY identity_service/ ./

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o server ./cmd/server

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /app/identity_service/server .
COPY --from=builder /app/identity_service/configs ./configs

EXPOSE 8082
EXPOSE 50053

CMD ["./server"]
