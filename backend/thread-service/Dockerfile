# Gunakan image golang versi terbaru
FROM golang:1.24

# Set working directory di dalam container
WORKDIR /app

# Copy semua file proyek ke dalam container
COPY . .

# Download dependency dan beresin module
RUN go mod tidy

# Build jadi binary dengan nama thread-service
RUN go build -o thread-service

# Expose port gRPC thread-service
EXPOSE 50054

# Jalankan binary saat container start
CMD ["./thread-service"]
