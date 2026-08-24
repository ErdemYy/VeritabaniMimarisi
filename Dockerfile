# 1. Build Stage
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Copy dependency files
COPY go.mod go.sum ./
RUN go mod download

# Copy the entire source code
COPY . .

# Build a statically linked Go binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bitcask-server ./main.go

# 2. Final Stage (Minimal Image)
FROM alpine:latest

WORKDIR /app

# Copy the compiled binary from the builder stage
COPY --from=builder /app/bitcask-server .

# Create the data directory for Bitcask logs
RUN mkdir -p /app/data

EXPOSE 50051

# Ensure the DB runs inside the expected WORKDIR, so `./data` maps to `/app/data`
CMD ["./bitcask-server"]
