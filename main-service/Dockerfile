# Gunakan image Go resmi sebagai base
FROM golang:1.24-alpine AS alpine

# Set working directory
WORKDIR /app

# Salin go.mod dan go.sum terlebih dahulu untuk memanfaatkan cache dependensi
COPY go.mod go.sum ./
RUN go mod download

# Salin sisa file proyek
COPY . .

# Build aplikasi
RUN go build -o main ./cmd/main.go

# Expose port
EXPOSE 3000

# Jalankan aplikasi
CMD ["./main"]