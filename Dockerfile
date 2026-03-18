# ══════════════════════════════════════════════════
# Literary Lions Forum — Multi-stage Docker Build
# ══════════════════════════════════════════════════

# Stage 1: Build
FROM golang:1.21-alpine AS builder

LABEL maintainer="Literary Lions Team"
LABEL description="Literary Lions Book Club Forum"
LABEL version="1.0"

# Install build dependencies for CGO (needed by go-sqlite3)
RUN apk add --no-cache gcc musl-dev

WORKDIR /app

# Copy dependency files first
COPY go.mod ./

# Copy source code
COPY . .

# Download and tidy dependencies
RUN go mod tidy

# Build the binary with CGO enabled
RUN CGO_ENABLED=1 GOOS=linux go build -o forum -ldflags="-s -w" ./cmd/main.go

# Stage 2: Runtime
FROM alpine:3.19

LABEL maintainer="Literary Lions Team"
LABEL description="Literary Lions Book Club Forum - Runtime"
LABEL version="1.0"

# Install runtime dependencies
RUN apk add --no-cache ca-certificates sqlite

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/forum .

# Copy templates and static assets
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/static ./static

# Create directories for data persistence
RUN mkdir -p /app/data /app/static/uploads

# Set environment variables
ENV PORT=8080
ENV DB_PATH=/app/data/forum.db

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD wget -qO- http://localhost:8080/ || exit 1

# Run the application
CMD ["./forum"]
