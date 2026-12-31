# Stage 1: Build the Go app
FROM golang:1.24.4 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o musicbox .

# Stage 2: Create a minimal runtime image
FROM python:3.12-slim

# Install yt-dlp dependencies
RUN apt-get update && apt-get install -y ffmpeg wget curl ca-certificates && rm -rf /var/lib/apt/lists/*
# yt-dlp needs its default extras and Deno to get past YouTube's checks
RUN pip install --no-cache-dir "yt-dlp[default]"
COPY --from=denoland/deno:bin-2.9.10 /deno /usr/local/bin/deno

# Create app directory
WORKDIR /app

# Copy built Go binary from builder stage
COPY --from=builder /app/musicbox .

# Listen on all interfaces so a published port can reach the server
ENV ADDR=0.0.0.0:3000
EXPOSE 3000

# Default command to run the server
CMD ["./musicbox"]
