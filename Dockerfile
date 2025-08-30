# Dockerfile para stress-test CLI
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN cd cmd && go build -o /stress-test main.go

FROM alpine:latest
COPY --from=builder /stress-test /stress-test
ENTRYPOINT ["/stress-test"]
