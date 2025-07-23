# Stage 1: Build the Go app
FROM golang:1.24.4 AS builder

WORKDIR /app

COPY . .

RUN go mod tidy
RUN go build -o musicbox .

# Stage 2: Create a minimal runtime image
FROM python:3.12-slim

# Install yt-dlp dependencies
RUN apt-get update && apt-get install -y ffmpeg wget curl ca-certificates && rm -rf /var/lib/apt/lists/*
RUN pip install --no-cache-dir yt-dlp

# Create app directory
WORKDIR /app

# Copy built Go binary from builder stage
COPY --from=builder /app/musicbox .

# Default command to run the server
CMD ["./musicbox"]
