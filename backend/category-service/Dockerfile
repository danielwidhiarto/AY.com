# Gunakan image resmi golang
FROM golang:1.24.2

# Set working directory di dalam container
WORKDIR /app

# Copy semua source code
COPY . .

# Download semua dependency
RUN go mod tidy

# Build menjadi binary
RUN go build -o category-service

# Expose port gRPC service
EXPOSE 50053

# Jalankan service saat container start
CMD ["./category-service"]
