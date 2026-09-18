# ==========================================
# 1. BASE STAGE (Shared caching for modules)
# ==========================================
FROM golang:1.27.0-alpine AS base
WORKDIR /app
RUN apk add --no-cache git
COPY go.mod go.sum ./
RUN go mod download

# ==========================================
# 2. DEVELOPMENT STAGE (With Air and Delve)
# ==========================================
FROM base AS development
# Install tools needed for debugging and live reloading
RUN apk add --no-cache build-base
RUN apk add --no-cache vim
RUN apk add --no-cache openssl

RUN go install github.com/air-verse/air@latest && go install github.com/go-delve/delve/cmd/dlv@latest

COPY . .
WORKDIR /app

# Runs air using the configuration file
CMD ["air", "-c", ".air.toml"]

# ==========================================
# 3. BUILDER STAGE (Compiles production binary)
# ==========================================
FROM base AS builder
COPY . .
# Direct production build (optimized, no debugging symbols)
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /main ./cmd/api

# ==========================================
# 4. PRODUCTION STAGE (Ultra-lightweight)
# ==========================================
FROM alpine:3.20 AS production
WORKDIR /
# Copy only the compiled binary from the builder stage
COPY --from=builder /main /main

# Expose app port (adjust to your app's port)
EXPOSE ${SERVER_PORT}

CMD ["/main"]