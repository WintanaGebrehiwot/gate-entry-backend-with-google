# Build Stage
FROM golang:1.26.1-alpine AS builder

WORKDIR /app

# Copy dependency files first for better caching
COPY go.mod go.sum ./
RUN go mod download

# Copy the entire project
COPY . .

# Install swag and generate documentation
RUN go install github.com/swaggo/swag/cmd/swag@latest && swag init -g cmd/api/main.go -o docs

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -o gate_entry_bin ./cmd/api/main.go

# Final Stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary from builder
COPY --from=builder /app/gate_entry_bin .

# (Optional) Copy migrations folder if you plan to run migrations inside the container
# COPY --from=builder /app/migrations ./migrations

EXPOSE 8080

CMD ["./gate_entry_bin"]