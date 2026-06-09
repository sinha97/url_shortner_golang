# Go & Redis URL Shortener

[![Go Version](https://img.shields.io/badge/Go-1.23+-00ADD8?style=flat-square&logo=go&logoColor=white)](https://golang.org/)
[![Redis](https://img.shields.io/badge/Redis-Alpine-DC382D?style=flat-square&logo=redis&logoColor=white)](https://redis.io/)
[![Docker Compose](https://img.shields.io/badge/Docker_Compose-Supported-2496ED?style=flat-square&logo=docker&logoColor=white)](https://www.docker.com/)
[![Fiber Framework](https://img.shields.io/badge/Fiber-v2-00C7B7?style=flat-square&logo=gofiber&logoColor=white)](https://gofiber.io/)

A highly efficient, Dockerized URL Shortener service built with **Go (Golang)** and **Fiber**, backed by **Redis** for blazing-fast lookups, persistence, and rate-limiting.

---

## 🚀 Features

- **Custom Short Links**: Option to define a custom short code alias.
- **Auto-Expiry**: Define a custom time-to-live (TTL) for shortened URLs.
- **IP-Based Rate Limiting**: Protection from abuse with integrated rate limiting (resets every 30 minutes).
- **Global Hit Counter**: Tracks total redirection requests.
- **Zero-Config Deployment**: Full containerization using Docker & Docker Compose.

---

## 📐 Architecture & Flow

The system uses two separate Redis databases to keep concerns isolated:
- **Redis Database 0**: Stores short URL mappings (`short_code` ➔ `original_url`).
- **Redis Database 1**: Manages rate-limiting quotas (`client_ip` ➔ `remaining_quota`) and hits counter (`counter`).

```mermaid
sequenceDiagram
    actor Client
    participant API as Fiber App (Port 3005)
    participant Redis0 as Redis DB 0 (URLs)
    participant Redis1 as Redis DB 1 (Metadata)

    %% Shorten flow
    Note over Client, Redis1: Shortening a URL (POST /api/v1)
    Client->>API: POST /api/v1 {url, short, expiry}
    API->>Redis1: Check IP rate limit
    Redis1-->>API: Rate limit remaining
    alt Rate Limit Exceeded
        API-->>Client: 429 Too Many Requests
    else Allowed
        API->>Redis0: Check if Custom Short Code exists
        alt Already in use
            API-->>Client: 403 Forbidden (Short code in use)
        else Available
            API->>Redis0: Set short_code = original_url (with TTL)
            API->>Redis1: Decrement IP rate limit
            API-->>Client: 200 OK {shortened_url, rate_limit, rate_limit_reset}
        end
    end

    %% Resolve flow
    Note over Client, Redis1: Resolving a URL (GET /:url)
    Client->>API: GET /:url
    API->>Redis0: Get original URL
    alt Not Found
        API-->>Client: 404 Not Found
    else Found
        API->>Redis1: Increment global hit counter
        API-->>Client: 301 Moved Permanently (Redirect to original URL)
    end
```

---

## 🛠️ Configuration

The application is configured using environment variables. You can copy the template file to set your custom config:

```bash
cp api/.env.example api/.env
```

### Environment Variables

| Variable | Description | Default |
| :--- | :--- | :--- |
| `DB_ADDR` | Redis address | `db:6379` (Docker) / `localhost:6379` (Local) |
| `DB_PASS` | Redis database password | `""` (no password) |
| `APP_PORT` | Port for the Fiber API server | `:3005` |
| `DOMAIN` | Domain used to construct shortened URLs | `localhost:3005` |
| `API_QUOTA` | Max API requests allowed per IP per 30 mins | `10` |

---

## 📦 Quickstart

### Option A: Using Docker Compose (Recommended)

To run the entire stack (Go Fiber API & Redis DB) with a single command:

1. Clone the repository and navigate to the project directory:
   ```bash
   cd url-shortner
   ```

2. Start the services:
   ```bash
   docker compose up -d --build
   ```

The API server will be live at `http://localhost:3005`.

---

### Option B: Running Locally

If you prefer to run the service locally without Docker:

1. **Start Redis** (must be listening on port `6379`).
2. Configure local environment variables in `api/.env`:
   ```env
   DB_ADDR="localhost:6379"
   DB_PASS=""
   APP_PORT=":3005"
   DOMAIN="localhost:3005"
   API_QUOTA=10
   ```
3. Navigate into the `api` folder:
   ```bash
   cd api
   ```
4. Install dependencies and run the server:
   ```bash
   go run main.go
   ```

---

## 🔌 API Reference

### 1. Shorten URL
Shorten a URL with optional expiry and custom code.

- **URL**: `/api/v1`
- **Method**: `POST`
- **Headers**: `Content-Type: application/json`
- **Body**:
  ```json
  {
    "url": "https://github.com/sinha97/url_shortner_golang",
    "short": "my-repo", 
    "expiry": 24
  }
  ```
  *(Note: `short` is optional. If not provided, a random 6-character uuid is generated. `expiry` is optional and defined in **hours** - defaults to `24`.)*

- **Response (200 OK)**:
  ```json
  {
    "url": "https://github.com/sinha97/url_shortner_golang",
    "short": "localhost:3005/my-repo",
    "expiry": 24,
    "rate_limit": 9,
    "rate_limit_reset": 29
  }
  ```

#### Example using `curl`
```bash
curl -X POST http://localhost:3005/api/v1 \
  -H "Content-Type: application/json" \
  -d '{"url": "https://google.com", "short": "google"}'
```

---

### 2. Resolve URL
Redirect to the target URL.

- **URL**: `/:url` (e.g. `/google`)
- **Method**: `GET`
- **Response**: `301 Redirect` to target URL.

#### Example using `curl`
```bash
curl -i http://localhost:3005/google
```

---

## 🐳 Docker Stack Details

- **`api` Container**: Built using a multi-stage Dockerfile starting from `golang:alpine` for compilation, resulting in a minimal final `alpine` container (approx 15-20MB) running as a non-root user (`appuser`) for security.
- **`db` Container**: Based on `redis:alpine` exposed on port `6379`.
