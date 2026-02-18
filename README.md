# Distributed Rate Limiter 🛡️

A high-performance, sharded rate limiting system built with **Go**, **Redis**, and **Lua**.

This project demonstrates how to scale rate limiting beyond a single Redis instance by distributing user data across a cluster of shards using consistent hashing.

## 🚀 Quick Start

Ensure you have [Docker](https://www.docker.com/) installed.

### 1. Launch the Cluster
Spin up 3 Redis shards and an Nginx Gateway:
```bash
docker-compose -f deployments/docker-compose.yml up -d --scale bouncer=3
```

### 2. Test the API
Use the Nginx Gateway (Port 80) to test different users. The response will show which Redis shard handled the request.
```bash
# Test User 'James' (Always lands on Shard 1)
curl -H "X-User-ID: james" http://localhost/api/protected

# Test User 'Sarah' (Always lands on Shard 0)
curl -H "X-User-ID: sarah" http://localhost/api/protected
```

## 🏗️ Architecture

- **`cmd/`**: Entry points for the `basic` and `sharded` versions.
- **`internal/`**: Core logic for `sharding` (CRC32 hashing) and `limiter` (Redis/Lua management).
- **`lua/`**: Atomic Atomic "Fixed Window" rate limit script.
- **`deployments/`**: Infrastructure as Code (Docker Compose & Nginx config).

## 🛠️ Key Concepts
- **Sharding**: Horizontal scaling of the state layer.
- **Consistent Hashing**: Ensuring users consistently hit the same shard.
- **Atomics**: Using Lua scripts to prevent race conditions in Redis.
- **Elasticity**: Scaling the Go application layer with Nginx load balancing.
