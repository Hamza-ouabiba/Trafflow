<p align="center">
  <img src="assets/trafflow-logo.svg" alt="Trafflow logo: traffic lanes routed across backend nodes" width="400">
</p>

# Trafflow

Trafflow is a lightweight HTTP load balancer written in Go. It distributes incoming requests across configured backends using round-robin routing and removes backends from rotation when their health checks fail.

## Features

- HTTP reverse proxy for multiple backends
- Round-robin request distribution
- Per-backend health-check URL and expected status code
- Configurable listening port and health-check interval
- Returns `503 Service Unavailable` when no backend is healthy

## Requirements

- Go 1.20 or later
- One or more HTTP or HTTPS backend services

## Run

From the project directory, start the load balancer with the default configuration:

```sh
go run .
```

By default, Trafflow reads `config.json` and listens on port `8000`.

To use a different configuration file, set `LB_CONFIG` before starting Trafflow.

PowerShell:

```powershell
$env:LB_CONFIG = "D:\path\to\config.json"
go run .
```

macOS or Linux:

```sh
LB_CONFIG=/path/to/config.json go run .
```

## Configuration

Edit `config.json` to set the listening port, health-check interval, and backend list:

```json
{
  "port": "8000",
  "health_check_interval_seconds": 5,
  "servers": [
    {
      "url": "http://localhost:8081",
      "health_check_url": "http://localhost:8081/healthz",
      "expected_status": 200
    },
    {
      "url": "http://localhost:8082",
      "health_check_url": "http://localhost:8082/ready",
      "expected_status": 204
    }
  ]
}
```

Each backend setting means:

| Field | Description |
| --- | --- |
| `url` | Base URL where requests are forwarded. |
| `health_check_url` | Full URL requested to check whether this backend is healthy. |
| `expected_status` | Exact HTTP status that marks the backend healthy. It defaults to `200` if omitted. |

`port` must be between `1` and `65535`. `health_check_interval_seconds` defaults to `5` if omitted and must be at least `1`. Health-check requests have a 3-second timeout.

Make sure each backend is running and its health-check URL returns the configured status. Trafflow checks backend health at startup and then at the configured interval. Requests are sent only to healthy backends.

## Project layout

```text
.
|- assets/
|  `- trafflow-logo.svg
|- backend.go        # Backend proxying and health checks
|- config.go         # JSON configuration loading and validation
|- config.json       # Example runtime configuration
|- loadbalancer.go   # Health polling and round-robin request selection
|- main.go           # Application startup and wiring
|- go.mod            # Go module definition
|- README.md
```
