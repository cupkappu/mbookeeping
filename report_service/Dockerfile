FROM golang:1.25-alpine AS builder
ENV GOTOOLCHAIN=auto

WORKDIR /app

COPY report_service/go.mod report_service/go.sum ./report_service/
COPY transaction_service/ ./transaction_service/

WORKDIR /app/report_service
RUN go mod download

COPY report_service/ ./

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o server ./cmd/server

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /app/report_service/server .
COPY --from=builder /app/report_service/configs ./configs

EXPOSE 8086

CMD ["./server"]
