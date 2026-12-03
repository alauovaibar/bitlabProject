# Build stage
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Install git and build dependencies
RUN apk add --no-cache git gcc musl-dev

# Copy dependency manifests
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build statically linked binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/main-service .

# Run stage
FROM alpine:3.20

WORKDIR /app

# Add ca-certificates and timezone data
RUN apk --no-cache add ca-certificates tzdata

# Copy compiled binary and migrations
COPY --from=builder /app/main-service /app/main-service
COPY --from=builder /app/migrations /app/migrations

# Expose default port
EXPOSE 8080

# Run the binary
CMD ["/app/main-service"]
