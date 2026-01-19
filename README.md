---

## Build and Run (Local)

Prerequisites: Go 1.22+

```bash
# build
go build -o bin/app ./cmd/server

# run (defaults: PORT=8080, CACHE_TTL=60s, HTTP_TIMEOUT=3s)
PORT=8080 CACHE_TTL=60s HTTP_TIMEOUT=3s ./bin/app

# run with Redis (falls back to memory cache if Redis unavailable)
PORT=8080 CACHE_TTL=60s HTTP_TIMEOUT=3s REDIS_HOST=localhost REDIS_PORT=6379 ./bin/app
```

## API Usage

```bash
# All supported pairs
curl -s "http://localhost:8080/api/v1/ltp"

# Specific pairs (repeated param)
curl -s "http://localhost:8080/api/v1/ltp?pair=BTC/USD&pair=BTC/EUR"

# Specific pairs (CSV)
curl -s "http://localhost:8080/api/v1/ltp?pairs=BTC/USD,BTC/CHF"
```

Response:

```json
{
  "ltp": [
    {"pair":"BTC/CHF","amount":49000.12},
    {"pair":"BTC/EUR","amount":50000.12},
    {"pair":"BTC/USD","amount":52000.12}
  ]
}
```

## Environment Variables

- `PORT`: server port (default `8080`)
- `CACHE_TTL`: per-pair cache TTL, e.g. `60s` (default `60s`)
- `HTTP_TIMEOUT`: upstream Kraken timeout, e.g. `3s` (default `3s`)

### Redis Cache (Optional)

The application supports Redis as a distributed cache. If Redis is not available, it automatically falls back to in-memory cache.

- `REDIS_HOST`: Redis server host (default `localhost`)
- `REDIS_PORT`: Redis server port (default `6379`)
- `REDIS_PASSWORD`: Redis password (optional, default empty)
- `REDIS_DB`: Redis database number (default `0`)

If Redis connection fails at startup, the application will log a warning and use in-memory cache instead.

Optional .env for development:

```bash
# Copy the example and edit values as needed
cp env.example .env

# Load into current shell (bash/zsh)
set -a; source .env; set +a
```

## Tests

```bash
# run all tests
go test ./...

# run only integration tests
go test -v ./test/integration

# optional live test against Kraken
TEST_LIVE_KRAKEN=1 go test -v ./test/integration -run Live
```

Run tests via Docker (no local Go needed):

```bash
# all tests
docker run --rm -v "$PWD":/src -w /src golang:1.22 go test ./...

# with race detector and coverage
docker run --rm -v "$PWD":/src -w /src golang:1.22 go test -race -cover ./...

# only integration tests
docker run --rm -v "$PWD":/src -w /src golang:1.22 go test -v ./test/integration

# optional live test against Kraken
docker run --rm -v "$PWD":/src -w /src -e TEST_LIVE_KRAKEN=1 golang:1.22 go test -v ./test/integration -run Live
```

## Docker

```bash
# build image
docker build -t go-exercise:latest .

# run container (inline env)
docker run --rm -p 8080:8080 -e PORT=8080 -e CACHE_TTL=60s -e HTTP_TIMEOUT=3s go-exercise:latest

# run with Redis (requires Redis container)
docker run --rm -p 8080:8080 \
  -e PORT=8080 -e CACHE_TTL=60s -e HTTP_TIMEOUT=3s \
  -e REDIS_HOST=redis -e REDIS_PORT=6379 \
  --link redis:redis \
  go-exercise:latest

# or using env file in deploy/env
cp deploy/env/dev.env.example deploy/env/dev.env
docker run --rm -p 8080:8080 --env-file deploy/env/dev.env go-exercise:latest
```

### Docker Compose (with Redis)

```yaml
version: '3.8'
services:
  app:
    build: .
    ports:
      - "8080:8080"
    environment:
      - PORT=8080
      - CACHE_TTL=60s
      - HTTP_TIMEOUT=3s
      - REDIS_HOST=redis
      - REDIS_PORT=6379
    depends_on:
      - redis
  
  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
```

Run with: `docker-compose up`

## Health Endpoints

- Liveness: `GET /healthz` → 200 OK
- Readiness: `GET /readyz` → 200 OK
