# ---------- BUILD STAGE ----------
FROM golang:1.25-alpine AS builder

# Set working directory inside container
WORKDIR /app

# Copy go mod files first (for caching)
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the Go binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o system-monitor


# ---------- RUN STAGE ----------
FROM alpine:latest

# Set working directory
WORKDIR /app

# Copy binary from builder stage
COPY --from=builder /app/system-monitor .

# Expose service port
EXPOSE 8080

# Run the binary
CMD ["./system-monitor"]
