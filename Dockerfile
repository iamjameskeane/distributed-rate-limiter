# --- Stage 1: Build the Binary ---
FROM golang:1.23-alpine AS builder

# Set working directory
WORKDIR /app

# Copy dependency files and download
COPY go.mod go.sum ./
RUN go mod download

# Copy the entire project
COPY . .

# Build the sharded bouncer binary
RUN go build -o bouncer cmd/bouncer-sharded/main.go

# --- Stage 2: Final Light Image ---
FROM alpine:latest

# Install ca-certificates for secure connections (just in case)
RUN apk --no-cache add ca-certificates

WORKDIR /app

# Copy the binary from the builder stage
COPY --from=builder /app/bouncer .

# Copy the Lua script (Our Go app expects it in lua/rate_limit.lua)
COPY lua/ ./lua/

# Expose the API port
EXPOSE 8080

# Run the bouncer
CMD ["./bouncer"]
