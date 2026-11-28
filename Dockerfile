# Build stage
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build static binary with stripped debug info
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o discord-audio-bridge .

# Runtime stage - distroless static
FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/discord-audio-bridge .

# Copy static files
COPY static/ ./static/

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["./discord-audio-bridge"]
