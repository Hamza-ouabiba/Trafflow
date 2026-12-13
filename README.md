<p align="center">
  <img src="assets/trafflow-logo.svg" alt="Trafflow logo: traffic lanes routed across backend nodes" width="400">
</p>

# Trafflow

Trafflow is a small HTTP reverse proxy that routes requests to configured services and distributes them across healthy replicas using round-robin selection.

## Run

From the project directory, run:

```sh
go run main.go service.go replica.go loadbalancer.go
```

The load balancer listens on port `9000`. Its services and replica addresses are defined in `main.go`.

| Service | Request path | Replicas |
| --- | --- | --- |
| `user-service` | `/users` | `localhost:8081`, `localhost:8082` |
| `payment-service` | `/payments` | `localhost:9091`, `localhost:9092` |

Requests to paths beginning with a configured service path are forwarded to one of that service's healthy replicas. Unknown paths receive `404`; if a service has no healthy replicas, requests receive `503`.

## Health checks

At startup and every five seconds, Trafflow requests `/health` from each replica. A replica is considered healthy when the request returns HTTP `200`. Proxy errors return `502 Bad Gateway`.

Each backend should expose `/health` and return `200` when it is ready to serve requests.

## Project layout

```text
.
|- assets/
|  `- trafflow-logo.svg
|- backend/
|  `- main.go         # Sample backend with a /health endpoint
|- loadbalancer.go   # Service routing, health polling, and request forwarding
|- main.go           # Service setup and application startup
|- replica.go        # Backend proxying and health checks
|- service.go        # Service definition and replica selection
`- README.md
```
