FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o pg18-monitor ./cmd/main.go

FROM alpine:latest

# Install required packages
RUN apk --no-cache add ca-certificates postgresql-client

WORKDIR /root/

# Copy the binary
COPY --from=builder /app/pg18-monitor .

# Create logs directory
RUN mkdir -p /app/logs

# Expose ports
EXPOSE 8090 8091

CMD ["./pg18-monitor"]