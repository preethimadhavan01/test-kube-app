# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go.mod and source files
COPY go.mod ./
COPY main.go ./

# Build the binary
RUN go build -o hello-server .

# Runtime stage
FROM alpine:3.19

# Install ca-certificates for HTTPS requests (if needed)
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary from builder
COPY --from=builder /app/hello-server .

# Expose the application port
EXPOSE 8080

# Run the binary
CMD ["./hello-server"]
