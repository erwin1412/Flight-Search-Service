# Flight Search Service

Sistem ini menyediakan **API pencarian penerbangan** menggunakan **Redis Stream** dan **SSE (Server-Sent Events)** untuk mendapatkan hasil secara real-time.

---

##  Endpoint

### POST `/api/flights/search`

Digunakan untuk **mengirim permintaan pencarian penerbangan**.

**URL:**

POST http://localhost:3000/api/flights/search
**Request Body:**

```json
{
    "from": "CGK",
    "to": "DPS",
    "date": "2025-07-10",
    "passengers": 1
}
```
**Response:**

```json
{
    "success": true,
    "message": "Search request submitted",
    "data": {
        "search_id": "15ad206b-7252-4ee9-b750-0cc3e136ebe2",
        "status": "processing"
    }
}
```
### GET `/api/flights/search/:search_id/stream`
Digunakan untuk **mendapatkan hasil pencarian penerbangan secara real-time** menggunakan **Server-Sent Events (SSE)**.
**URL:**
GET http://localhost:3000/api/flights/search/:search_id/stream
EXAMPLE URL: GET http://localhost:3000/api/flights/search/15ad206b-7252-4ee9-b750-0cc3e136ebe2/stream
**Response:**

```json
{
    "results": [
        {
            "id": "flight-uuid-16",
            "airline": "Batik Air",
            "flight_number": "ID567",
            "from": "CGK",
            "to": "SUB",
            "departure_time": "2025-07-10 10:00",
            "arrival_time": "2025-07-10 13:00",
            "price": 850000,
            "currency": "IDR",
            "available": true
        }
    ],
    "search_id": "15ad206b-7252-4ee9-b750-0cc3e136ebe2",
    "status": "completed"
}
```

## unit test
Untuk menjalankan unit test, pastikan Anda telah menginstal semua dependensi yang diperlukan. Kemudian, jalankan perintah berikut:

```bash
cd main-service/handler
go test -v
```

## Docker
Untuk menjalankan aplikasi ini menggunakan Docker, pastikan Anda telah menginstal Docker di sistem Anda. Kemudian, ikuti langkah-langkah berikut:
```bash
docker-compose build --no-cache
docker-compose up
```