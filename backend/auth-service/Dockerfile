# Gunakan image golang
FROM golang:1.24

# Set working directory
WORKDIR /app

# Copy semua file ke container
COPY . .

# Download dependencies
RUN go mod tidy

# Build binary
RUN go build -o auth-service

# Expose port gRPC
EXPOSE 50051

# Jalankan binary
CMD ["./auth-service"]
