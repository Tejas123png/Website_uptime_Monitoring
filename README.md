# Website Uptime Monitoring System

A full-stack website uptime monitoring application built with **Go**, **Supabase PostgreSQL**, and **React + Vite**. It registers public HTTP/HTTPS endpoints, runs automated background health checks on a configurable interval, records response times and availability history, and visualizes metrics in a responsive dashboard with light/dark mode.

---

## Features

- **Website Management (CRUD):** Register, list, inspect, and delete monitored websites via REST APIs and the web dashboard.
- **Automated Background Scheduler:** Runs monitoring cycles automatically (default `60s`, configurable via `MONITOR_INTERVAL`) using `time.Ticker`, with overlap prevention (`atomic.Bool`) and graceful shutdown (`os/signal` + `context.Context`).
- **Bounded Concurrent Checks:** Uses a fixed worker pool (`sync.WaitGroup` + `jobs` channel, max 5 concurrent workers) so slow endpoints don't block other checks or exhaust resources.
- **Accurate UP/DOWN Classification:**
  - `200–399` → `UP`
  - `400–599`, timeouts, DNS/network errors → `DOWN`
  - Detects hosting provider fallback responses (e.g., `x-railway-fallback: true`) and marks stopped deployments as `DOWN`.
- **SSRF Protection:** Validates `http`/`https` schemes and blocks `localhost`, loopback, private networks (`10.x`, `172.16.x`, `192.168.x`), and cloud metadata IPs (`169.254.169.254`) at registration, DNS resolution, and redirects.
- **Dashboard & Analytics:**
  - Live summary cards (Total, UP, DOWN, Average Response Time).
  - Auto-refresh polling (configurable `VITE_POLL_INTERVAL_MS`, default `15000` ms) plus on-demand **Check Now** and **Refresh** actions.
  - Website details view with **Recharts** response-time area chart, availability timeline strip, time-range filters (`All time`, `Last 24h`, `Last 7d`), and SQL-aggregated uptime statistics.
  - Light and Dark mode toggle persisted in `localStorage`.

---

## Tech Stack

- **Backend:** Go (`net/http`, `log/slog`, `sync`, `time`, `context`, `os/signal`), `github.com/jackc/pgx/v5` (`pgxpool`)
- **Database:** Supabase PostgreSQL
- **Frontend:** React, Vite, Recharts, CSS custom properties

---

## Project Structure

```text
website_uptime_monitoring_system/
├── backend/
│   ├── cmd/
│   │   └── server/
│   │       └── main.go              # Entry point, env loading, CORS, graceful shutdown
│   ├── internal/
│   │   ├── database/
│   │   │   ├── db.go                # pgxpool connection, parameterized SQL queries & stats
│   │   │   └── db_test.go
│   │   ├── handlers/
│   │   │   └── website_handler.go   # REST API handlers
│   │   ├── models/
│   │   │   └── website.go           # Website, MonitoringResult, WebsiteStats structs
│   │   ├── monitor/
│   │   │   ├── checker.go           # HTTP client, SSRF guards, status classification
│   │   │   ├── checker_test.go
│   │   │   └── worker.go            # Bounded worker pool & slog cycle logging
│   │   └── scheduler/
│   │       ├── scheduler.go         # time.Ticker loop & overlap prevention
│   │       └── scheduler_test.go
│   ├── .env.example
│   ├── .gitignore
│   └── go.mod
├── frontend/
│   ├── src/
│   │   ├── components/              # Sidebar, SummaryCards, WebsiteTable, Modals, Charts
│   │   ├── pages/                   # DashboardPage, WebsiteDetailsPage
│   │   ├── services/api.js          # Fetch API client
│   │   ├── utils/format.js          # Formatting & form validation helpers
│   │   ├── App.jsx
│   │   ├── main.jsx
│   │   └── index.css
│   ├── .env.example
│   ├── .gitignore
│   ├── index.html
│   ├── package.json
│   └── vite.config.js
└── README.md
```

---

## Database Setup (Supabase SQL Editor)

Run the following SQL in your Supabase **SQL Editor** to create the required tables:

```sql
CREATE TABLE IF NOT EXISTS websites (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    url TEXT NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS monitoring_results (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    website_id BIGINT NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    status VARCHAR(10) NOT NULL CHECK (status IN ('UP', 'DOWN')),
    status_code INTEGER,
    response_time_ms BIGINT NOT NULL,
    error_message TEXT,
    checked_at TIMESTAMPTZ DEFAULT NOW()
);
```

---

## Getting Started

### 1. Backend Setup

```powershell
cd backend
cp .env.example .env
```

Update `backend/.env` with your Supabase PostgreSQL connection string (use the **Session Pooler** URI if your network does not support IPv6, and URL-encode any special characters in the password such as `@` → `%40`):

```env
PORT=8080
DATABASE_URL=postgresql://postgres.<project-ref>:<password>@aws-0-<region>.pooler.supabase.com:5432/postgres?sslmode=require
MONITOR_INTERVAL=60s
CORS_ORIGIN=http://localhost:5173
```

Start the Go server:

```powershell
go run ./cmd/server
```

### 2. Frontend Setup

```powershell
cd frontend
cp .env.example .env
npm install
npm run dev
```

Open `http://localhost:5173` in your browser.

---

## REST API Reference

| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/health` | Health check (`{"status":"ok"}`) |
| `POST` | `/api/websites` | Register a website (`{"name", "url"}`) |
| `GET` | `/api/websites` | List all websites with their latest check status |
| `GET` | `/api/websites/{id}` | Get a single website by ID |
| `DELETE` | `/api/websites/{id}` | Delete a website and its monitoring history |
| `GET` | `/api/websites/{id}/results?hours=0` | Get check history (`hours` optional, `0` = all time) |
| `GET` | `/api/websites/{id}/stats?hours=0` | Get uptime %, check counts, and avg response time |
| `POST` | `/api/monitor/run` | Trigger an immediate concurrent monitoring cycle |

---

## Running Tests

### Backend

```powershell
cd backend
go test -count=1 -v ./...
go vet ./...
```

### Frontend

```powershell
cd frontend
npm run build
```
