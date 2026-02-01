FROM golang:1.25-alpine AS builder
ENV GOTOOLCHAIN=auto
ENV GO111MODULE=on

RUN apk add --no-cache git

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -mod=mod -o server ./cmd/server

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /app/server .
COPY --from=builder /app/configs/config.yaml ./config.yaml

EXPOSE 8080
EXPOSE 50054

CMD ["./server"]
