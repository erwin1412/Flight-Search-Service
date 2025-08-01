# Gunakan image Go resmi sebagai base
FROM golang:1.24-alpine AS alpine
# Set working directory
WORKDIR /app

# Salin go.mod dan go.sum terlebih dahulu
COPY go.mod go.sum ./
RUN go mod download

# Salin sisa file proyek dan sample.json
COPY . .
COPY data/sample.json data/sample.json

# Build aplikasi
RUN go build -o provider ./cmd/main.go


# Jalankan aplikasi
CMD ["./provider"]