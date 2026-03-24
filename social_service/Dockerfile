FROM golang:1.25-alpine AS builder
ENV GOTOOLCHAIN=auto
ENV GO111MODULE=on

RUN apk add --no-cache git

WORKDIR /app

COPY social_service/go.mod social_service/go.sum ./social_service/
COPY pkg/security/ ./pkg/security/

WORKDIR /app/social_service
RUN go mod download

COPY social_service/ ./

RUN CGO_ENABLED=0 GOOS=linux go build -mod=mod -o server ./cmd/server

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /app/social_service/server .
COPY --from=builder /app/social_service/configs/config.yaml ./config.yaml

EXPOSE 8083
EXPOSE 50054

CMD ["./server"]
