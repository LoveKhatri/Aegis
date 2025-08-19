# Stage 1: Build
FROM golang:1.23.0 AS builder

# Install required tools
RUN apk add --no-cache git curl bash

WORKDIR /app

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build
COPY . .
RUN go build -o main .

# Stage 2: Run
FROM alpine:latest

WORKDIR /app
COPY --from=builder /app/main .
COPY --from=builder /app/.env . 

EXPOSE 8080

CMD ["./main"]
