# 🔗 URL Shortener Service (Golang)

A high-performance URL shortener service built with **Golang**, designed for scalability and low latency. The system leverages **Redis** for distributed locking and caching, and **Kafka** for asynchronous event processing.

* 🔗 Challenge link: [https://roadmap.sh/projects/url-shortening-service](https://roadmap.sh/projects/url-shortening-service)
* 🎯 Goal: Build a scalable URL shortener covering real-world backend concerns such as:

  * Concurrency handling
  * Distributed systems design
  * Caching strategies
  * Asynchronous processing

While the original challenge provides a baseline, this implementation extends it with:

* Redis-based **distributed locking**
* Redis **caching layer**
* Kafka-based **event-driven click tracking (fire-and-forget)**
* Production-oriented architecture considerations


## 🚀 Features

* 🔐 **Distributed Locking (Redis)**

  * Prevents duplicate short URL generation under concurrent requests
  * Ensures idempotency when creating new short links

* ⚡ **High-speed Caching (Redis)**

  * Frequently accessed short URLs are cached to reduce database load
  * Significantly improves redirection latency

* 📩 **Asynchronous Click Tracking (Kafka)**

  * Click events are published to Kafka in a **fire-and-forget** manner
  * Avoids blocking the main request flow
  * Enables scalable downstream processing (analytics, aggregation, etc.)

* 🧵 **Concurrency Optimized (Goroutines)**

  * Efficient request handling using Go’s lightweight concurrency model

---

## 🏗️ Architecture Overview

```
Client
  │
  ▼
API Server (Go - net/http)
  │
  ├── Redis (Cache + Distributed Lock)
  │
  ├── Database (Persistent Storage)
  │
  └── Kafka Producer (Click Events - Async)
           │
           ▼
     Kafka Consumer
           │
           ▼
   Click Count Aggregator (DB अपडेट)
```

---

## 🔄 Flow

### 1. Create Short URL

1. Client sends original URL
2. Service:

   * Acquires **Redis distributed lock**
   * Checks if URL already exists
   * Generates short code
   * Stores in DB
   * Releases lock
3. Returns short URL

---

### 2. Redirect & Track Click

1. User accesses short URL
2. Service:

   * Checks **Redis cache**
   * Falls back to DB if cache miss
   * Returns HTTP redirect
   * Publishes click event to Kafka (**non-blocking**)

---

### 3. Click Count Processing

1. Kafka consumer reads events
2. Aggregates click counts
3. Updates database asynchronously

---

## 🛠️ Tech Stack

* **Language:** Golang
* **HTTP Server:** `net/http`
* **Cache & Locking:** Redis
* **Message Queue:** Kafka
* **Database:** (e.g., MongoDB / PostgreSQL)

---

## ⚙️ Running Locally

### Prerequisites

* Go 1.20+
* Redis
* Kafka

### Setup

```bash
git clone https://github.com/PhamManh2911/go-shorten-url
cd go-shorten-url

docker compose up -d

go mod tidy
go run app/http/main.go # for http application
go run app/consumer/main.go # for consumer click count
```

---

## 📊 Performance Considerations

* **Non-blocking Kafka producer** reduces request latency
* **Redis caching** minimizes DB hits
* **Distributed locking** avoids race conditions in high concurrency
* Designed to scale horizontally with multiple instances

---

## 🧪 Load Testing

You can benchmark using tools like:

```bash
wrk -t10 -c200 -d10s http://localhost:3000/{shortCode}
```

---

## 📌 Future Improvements

* Rate limiting
* Expiration support for short URLs
* Analytics dashboard
* Custom alias support
* Sharding / partitioning strategy

---

## 🤝 Contributing

Pull requests are welcome. For major changes, please open an issue first.

---

## 📄 License

MIT License
