# ⚡ Flash Engine - High Concurrency Flash Sale System

> **A robust simulation of a flash sale backend designed to handle race conditions and high-traffic scenarios.**

![Go](https://img.shields.io/badge/go-%2300ADD8.svg?style=for-the-badge&logo=go&logoColor=white)
![Next JS](https://img.shields.io/badge/Next-black?style=for-the-badge&logo=next.js&logoColor=white)
![Postgres](https://img.shields.io/badge/postgres-%23316192.svg?style=for-the-badge&logo=postgresql&logoColor=white)
![Redis](https://img.shields.io/badge/redis-%23DD0031.svg?style=for-the-badge&logo=redis&logoColor=white)

## 🌐 Live Demo

| Component         | URL                                                                                   | Status  |
| :---------------- | :------------------------------------------------------------------------------------ | :------ |
| **Frontend (UI)** | [https://flash-engine-fe.vercel.app](https://flash-engine-fe.vercel.app)             | 🟢 Live |
| **Backend (API)** | [https://different-silverfish-nappiz-f2c10000.koyeb.app](https://different-silverfish-nappiz-f2c10000.koyeb.app/ping) | 🟢 Live |

---

## 🧐 The Problem

In a real-world *flash sale* scenario, thousands of users try to purchase the same product with very limited stock (e.g., 5 items) at almost the exact same time (within the same millisecond).

Without proper *concurrency* handling, a classic problem appears: **Race Condition**.

- User A sees stock = 1  
- User B sees stock = 1  
- Both click **“Buy”** at the same time  
- A naive database update will allow both transactions  
- **Result:** Final stock becomes `-1` (overselling) — fatal for e-commerce

---

## 💡 The Solution

This project is built with **Go (Golang)** for high performance and uses **Caching & Locking with Redis** to safely handle traffic spikes.

1. **Request Handling:** Backend can accept thousands of purchase requests.  
2. **Redis Atomic Operation:** Redis is used for very fast stock checks and *atomic decrement* (or distributed locking) **before** touching the primary database.  
3. **Data Persistence:** Only valid transactions are safely persisted to PostgreSQL.

---

## 🏗️ Tech Stack & Infrastructure (Free Tier Architecture)

This project follows a **microservices-inspired** architecture and is deployed fully on **serverless / free-tier cloud** services.

### 1. Backend Service 🧠

- **Language:** Go (Golang) 1.24  
- **Framework:** Gin Gonic  
- **Deployment:** **Koyeb** (Serverless Container)  
- **Region:** Washington, D.C., USA (US East)  

### 2. Database & Cache 💾

- **Primary Database:** **Neon.tech** (Serverless PostgreSQL)  
  - *Region:* AWS US East 1 (N. Virginia)  
- **Caching & Locking:** **Upstash** (Serverless Redis)  
  - *Region:* AWS US East 1 (N. Virginia)  

### 3. Frontend 🎨

- **Framework:** Next.js (React) + TypeScript  
- **Styling:** Tailwind CSS  
- **Deployment:** **Vercel**  
- **Region:** Global Edge Network  

---

## ⚠️ Performance Disclaimer (Why Does It Feel a Bit Laggy?)

If you are accessing this app from **Southeast Asia / Indonesia**, you may notice an extra delay of around **500ms – 800ms** when making requests (Login / Purchase).

**Why?**  
To maximize processing performance and database reliability (avoid cross-region DB timeouts), the entire backend infrastructure is colocated in a single region: **US East**.

- **Data Route:** User (Asia) ➝ Request (US) ➝ DB Processing (US) ➝ Response (Asia)  
- **Physics:** The physical distance (~16,000 km) adds unavoidable latency over undersea cables  

For users located in **North America**, response times are typically **instant (< 50ms)**.  
This is a deliberate architectural **trade-off** given the constraints of free-tier infrastructure.

---

## 📉 The "10k RPS" Paradox: Latency vs Throughput

You might ask:  
**“If this engine can handle 10,000 requests per second, why does it still take ~1 second to load on my browser?”**

It’s critical to separate two different metrics:

1. **Latency (Speed of Travel)**  
   How long it takes for a single request/response to travel between your device and the server.  
   - Scenario: You are in Indonesia 🇮🇩, the server is in the US 🇺🇸  
   - Result: High latency (~600ms). A single page may feel “slow”.

2. **Throughput (Capacity)**  
   How many requests the server can process concurrently per unit of time.  
   - Scenario: 10,000 users press **“Buy”** in the same millisecond  
   - Result: Go routines and Redis locking handle the queue without crashing or overselling  

**Analogy:**  
The server is a **Ferrari**. It’s extremely fast.  
But if it has to drive from **Jakarta to New York** to deliver a pizza, it will still take a long time.  
The Ferrari is not slow — the **distance** is just huge.

---

## 🚀 Key Features

- ✅ **JWT-based Authentication** with secure headers  
- ✅ **High-Performance Product Listing** (cached reads)  
- ✅ **Flash Sale Purchase Engine** that handles race conditions  
- ✅ **Stock Synchronization** between Redis ↔ Postgres  
- ✅ **Microservice-ready architecture** with clear separation of concerns  

---

## 🛠️ Installation & Local Setup

Want to feel the raw engine performance without internet latency?  
Run everything **locally**.

### Prerequisites

- **Go** (v1.23+)  
- **Node.js** (v18+) & **npm** or **yarn**  
- **PostgreSQL** (local install or Docker)  
- **Redis** (local install or Docker)  

---

### 1. Clone the Repository

```bash
git clone https://github.com/Nappiz/flash-engine.git
cd flash-engine
```

---

### 2. Backend Setup (Go)

The backend requires access to both Postgres and Redis.

1. Make sure you’re in the backend root directory.  
2. Create a `.env` file based on the template below:

```bash
# .env
PORT=8080
GIN_MODE=debug

# Database Configuration (Adjust with your local credentials)
DB_SOURCE=postgresql://postgres:password@localhost:5432/flash_db?sslmode=disable

# Redis Configuration
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
# Leave password empty if running local Redis without auth
```

3. Install dependencies and run the server:

```bash
go mod tidy
go run cmd/api/main.go
```

Expected output:

```text
Server running on port 8080
```

---

### 3. Frontend Setup (Next.js)

If the frontend is in a separate directory, switch into it.  
Create a `.env.local` file:

```bash
# .env.local
NEXT_PUBLIC_API_URL=http://localhost:8080
```

Install dependencies and start the dev server:

```bash
npm install
npm run dev
```

Open `http://localhost:3000` in your browser.

---

## 🐳 Pro Tip: Running Services with Docker

If you don’t want to install Postgres and Redis manually, use Docker:

```bash
# Run Postgres
docker run --name flash-postgres   -e POSTGRES_PASSWORD=password   -e POSTGRES_DB=flash_db   -p 5432:5432   -d postgres:alpine

# Run Redis
docker run --name flash-redis   -p 6379:6379   -d redis:alpine
```

---

## 🧪 How to Test High Concurrency (Stress Test)

If you want to **prove** the engine’s capability, a manual browser click test is useless.  
You need a **load testing tool**.

⚠️ **Warning**  
Do **not** aggressively hammer the **production** URL (Koyeb).  
You may hit free-tier limits or trigger anti-DDoS protections.  
For accurate benchmarking with minimal network noise, test it **locally**.

### Step-by-Step Local Benchmark

#### 1. Run Backend Locally

Ensure Go is installed and `.env` is properly configured.

```bash
go run cmd/api/main.go
# Server starts on localhost:8080
```

#### 2. Install a Load Tester (Hey)

**macOS / Linux:**

```bash
brew install hey
```

**Windows:**  
Download the `hey` binary from the official repository (or use WSL).

#### 3. Benchmark Read Throughput (Products Endpoint)

Simulate **200 concurrent users** sending **2000 GET requests** to the `/products` endpoint:

```bash
hey -n 2000 -c 200 http://localhost:8080/products
```

**Example Output (On a typical laptop):**

```text
Summary:
  Total:        0.4512 secs
  Slowest:      0.1203 secs
  Fastest:      0.0011 secs
  Average:      0.0085 secs
  Requests/sec: 4432.12  <-- Look at this number!
```

#### 4. Benchmark Purchase Logic (Race Condition, POST + JSON)

The `/purchase` endpoint is protected (JWT) and expects a JSON body.
First, login via Postman/cURL to get a valid **Bearer Token**.

Example: set a product’s stock to `100`, then simulate **500 purchase attempts**:

```bash
# Replace YOUR_TOKEN_HERE with a real JWT from login response
hey -n 500 -c 100 \
  -m POST \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -d '{"product_id": 1}' \
  http://localhost:8080/purchase
```

After the test:

- Check the database for that product’s stock.  
- Final stock **must be exactly `0`**.  
- There should be **no negative stock** and **no overselling**.
- You should see logs indicating rejected requests when stock hit 0. 

---

Project created by **Badruzzaman Nafiz** – 2025
