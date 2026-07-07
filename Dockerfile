# syntax=docker/dockerfile:1

# Build stage
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Install git for downloading dependencies (often needed for Go)
RUN apk add --no-cache git

# Copy go.mod and go.sum (if exists) first to leverage Docker cache
COPY go.mod ./
# If there is a go.sum, uncomment the following line
# COPY go.sum ./

# Download dependencies
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build a statically linked binary
# CGO_ENABLED=0 ensures the binary runs on a scratch image
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /datahow-flags .

# Final stage
# Using scratch for the absolute smallest possible image size and security
FROM scratch

# Set working directory
WORKDIR /

# Copy the binary from the builder stage
COPY --from=builder /datahow-flags /datahow-flags

# Expose the default port
EXPOSE 8080

# Run the binary
ENTRYPOINT ["/datahow-flags"]
