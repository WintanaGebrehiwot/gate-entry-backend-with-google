# Build Stage
FROM golang:1.26.1-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .

# Change the path from "." to "./cmd/api/main.go"
RUN CGO_ENABLED=0 GOOS=linux go build -o gate_entry_bin ./cmd/api/main.go

# Final Stage
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/gate_entry_bin .
EXPOSE 8080
CMD ["./gate_entry_bin"]