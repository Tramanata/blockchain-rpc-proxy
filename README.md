# EVM JSON-RPC Load Balancer & Caching Proxy

A lightweight, zero-dependency JSON-RPC reverse proxy written in Go. It load-balances requests across multiple Base Mainnet (or any EVM-compatible) RPC nodes with round-robin routing, automatic health and block-lag detection, and an in-memory TTL response cache.

## Features

- **Round-Robin Load Balancing** — Distributes `POST /rpc` requests across healthy upstream nodes (`pool.go`) using thread-safe `sync.RWMutex` coordination.
- **Active Health Checks & Block-Lag Detection** — Polls every upstream node on startup and every `10s` using `eth_blockNumber` (`health.go`). Tracks latency and block height, automatically marking unreachable nodes or nodes lagging more than `5` blocks behind the pool leader as unhealthy.
- **In-Memory TTL Caching** — Caches successful (`200 OK`) JSON-RPC responses for allowlisted methods in a `sync.Map` with a `5s` TTL and background expiration cleanup every `5s` (`cache.go`). Exposes cache status via the `X-Cache` response header (`HIT` / `MISS`).
- **Node Status API** — Exposes live pool health, block numbers, and latencies via `GET /health`.
- **Standard Library Only** — Zero external dependencies; requires Go 1.23+.

## Project Structure

```text
.
├── main.go      # HTTP server (:8080), route registration, /rpc and /health handlers
├── pool.go      # Node & NodePool types and round-robin node selection
├── health.go    # Periodic eth_blockNumber health checks and block-lag detection
├── cache.go     # Thread-safe TTL cache, method allowlist, and background cleanup
└── go.mod       # Go module definition (Go 1.23.3)
```

## Getting Started

### Prerequisites

- [Go 1.23.3+](https://go.dev/dl/)

### Run Locally

```bash
go run .
```

The server starts on `http://localhost:8080`.

### Build Binary

```bash
go build -o rpc-proxy .
./rpc-proxy
```

## API Reference

### `POST /rpc`

Forwards a JSON-RPC 2.0 request to the next healthy upstream node, or serves a cached response if the method is in `CacheAllowList`.

**Example:**

```bash
curl -i -X POST http://localhost:8080/rpc \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"eth_blockNumber","params":[],"id":1}'
```

**Response Headers:**

- `Content-Type: application/json`
- `X-Cache: HIT` or `X-Cache: MISS`

**Error Status Codes:**

- `503 Service Unavailable` — No healthy upstream nodes are currently available.
- `502 Bad Gateway` — Request to the selected upstream node failed.

### `GET /health`

Returns the current state of all upstream nodes in the pool.

**Example:**

```bash
curl http://localhost:8080/health
```

**Sample Response:**

```json
[
  {
    "URL": "https://mainnet.base.org",
    "Healthy": true,
    "BlockNumber": 24500123,
    "Latency": 142810200
  },
  {
    "URL": "https://base-rpc.publicnode.com",
    "Healthy": true,
    "BlockNumber": 24500123,
    "Latency": 98421500
  },
  {
    "URL": "https://1rpc.io/base",
    "Healthy": true,
    "BlockNumber": 24500122,
    "Latency": 165304100
  }
]
```

> Note: `Latency` is serialized as Go `time.Duration` (nanoseconds).

## Configuration

Configuration values are currently defined in code:

| Setting | Location | Default Value |
| --- | --- | --- |
| Listen address | `main.go` | `:8080` |
| Upstream RPC URLs | `main.go` | `https://mainnet.base.org`, `https://base-rpc.publicnode.com`, `https://1rpc.io/base` |
| Upstream HTTP timeout | `main.go` | `10s` |
| Health check interval | `main.go` | `10s` |
| Max allowed block lag | `health.go` (`maxLag`) | `5` blocks |
| Cache TTL | `main.go` (`rpcHandler`) | `5s` |
| Cache cleanup interval | `main.go` | `5s` |
| Cacheable RPC methods | `cache.go` (`CacheAllowList`) | `[]string{"a", "b", "c"}` *(placeholder)* |

> **Tip:** Update `CacheAllowList` in `cache.go` with the JSON-RPC methods you want to cache (for example, `eth_chainId`, `eth_getBlockByNumber`, or `eth_call`).