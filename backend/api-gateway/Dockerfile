# Gunakan base image Golang
FROM golang:1.24

# Set working directory di container
WORKDIR /app

# Copy go.mod dan go.sum untuk download dependencies
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# ✅ Install versi swag yang stabil dan kompatibel
RUN go install github.com/swaggo/swag/cmd/swag@v1.8.12

# Copy semua file dari project lokal ke container
COPY . .

# Download dependencies lagi (kalau ada yang baru)
RUN go mod tidy

# Generate docs
RUN swag init

# Build binary executable
RUN go build -o api-gateway

# Buka port 8080 buat HTTP API Gateway
EXPOSE 8080

# Jalankan binary
CMD ["./api-gateway"]
