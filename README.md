# Go Payment Service

A mini concurrent payment processing service built with Go and Gin.  
This project demonstrates asynchronous transaction processing using Goroutines, concurrency-safe shared state management using RWMutex, and RESTful API design.

---

## Features

- Create payment transactions
- Asynchronous payment processing
- Concurrent request handling
- Transaction status tracking
- Transaction statistics API
- Concurrency-safe in-memory storage
- REST APIs using Gin framework

---

## Tech Stack

- Go
- Gin
- Goroutines
- RWMutex
- UUID
- REST API

---

## Architecture

```text
Client Request
      │
      ▼
Gin HTTP API
      │
      ▼
In-Memory Store (map + RWMutex)
      │
      ▼
Async Processing via Goroutines
      │
      ▼
Transaction Status Updates
```

---

## API Endpoints

### Create Transaction

```http
POST /transaction/create
```

### Request

```json
{
  "amount": 1000,
  "referenceId": "ORD123"
}
```

### Response

```json
{
  "transactionId": "TXN123456",
  "amount": 1000,
  "referenceId": "ORD123",
  "status": "processing"
}
```

---

## Get Transaction Status

```http
GET /transaction/:id
```

### Response

```json
{
  "transactionId": "TXN123456",
  "amount": 1000,
  "referenceId": "ORD123",
  "status": "success"
}
```

---

## Get Transaction Statistics

```http
GET /transaction/stats
```

### Response

```json
{
  "total": 1000,
  "processing": 12,
  "success": 940,
  "failed": 48
}
```

---

## Async Processing Logic

- Transactions are initially marked as `processing`
- Payment processing happens asynchronously using Goroutines
- Simulated processing delay: 2–5 seconds
- Randomized outcome:
  - 80% → success
  - 20% → failed

---

## Concurrency Handling

The service uses:

- `sync.RWMutex`
- Goroutines
- Safe shared-memory access

to prevent race conditions while handling concurrent requests.

---

## Run Locally

### Clone Repository

```bash
git clone https://github.com/YOUR_USERNAME/go-payment-service.git
```

### Install Dependencies

```bash
go mod tidy
```

### Run Application

```bash
go run main.go
```

Server starts on:

```text
http://localhost:8080
```

---

## Future Improvements

- PostgreSQL integration
- Redis caching
- Payment retry mechanism
- Webhook support
- Idempotency handling
- Docker support
- Structured logging
- Unit & integration testing

---

## Learning Concepts Demonstrated

- Goroutines
- Channels
- Mutex / RWMutex
- REST API Design
- Async Processing
- Shared Memory Synchronization
- Backend Service Structuring
- Transaction State Management

---

## License

MIT
