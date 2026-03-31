# Lumina platform

This project provides a interface for interacting with a service of **Large Language Model (LLM)**.

## Required

Version:
- Golang (Go): 1.25.4
- github.com/nexula-rg/go-lumina

## Overview

The service provides an HTTP API that allows you to:
- Check the API status
- Send a requests to the LLM

## API Endpoints

| Method | Endpoint                     | Description                                                 |
|--------|------------------------------|-------------------------------------------------------------|
| GET    | `/health`                    | Check the API status                                        |
| POST   | `/api/v1/chat`               | Send a request to the LLM                                   |

## Example requests for Lumina platform

1) GET /health
```bash
curl -X GET http://localhost:8080/health
```

2) POST /api/v1/chat
```bash
curl -X POST http://localhost:8080/api/v1/chat \
  -H "Content-Type: application/json" \
  -d '{
    "question": "question",
  }'
```

## Deploy Lumina platform

### Deploy Lumina platform without Docker
1) Install libs
```bash
mkdir -p local-deps \
  [ -d local-deps/go-lumina ] || git clone https://github.com/nexula-rg/go-lumina.git ./local-deps/go-lumina \
  go mod tidy
```

or

```bash
make install
```

2) Compile Lumina platform
```bash
make
```

3) Set environment variable

```bash
export CONFIG_PATH="config/config.yaml" \
  export API_POST="localhost" \
  export API_PORT="8080" \
  export LUMINA_URL="http://localhost:8080"
```

4) Launch Lumina platform
```bash
make launch
```

5) Run Lumina platform without local executable file
```bash
make run
```

### Deploy Lumina platform in Docker container

1) Download go-lumina SDK at directory `local-deps`
```bash
mkdir -p local-deps \
  git clone https://github.com/nexula-rg/go-lumina.git ./local-deps/go-lumina/
```
> go-lumina must be in local-deps, because docker can't download library from private directory

2) Make image
```bash
docker build -t lumina-platform-image .
```

or

```bash
make build-image
```

3) Run container
```bash
docker run --name lumina-platform \
  -v "$PWD/config:/lumina-platform/config" \
  --env-file config/.env \
  -p 8080:8080 \
  lumina-platform-image
```

> On Windows use $(pwd -W) instead $PWD

or

```bash
make run-container
```

4) Start container
```bash
docker start lumina-platform
```

or

```bash
make start
```

5) Stop container
```bash
docker stop lumina-platform
```

or

```bash
make stop
```

## Testing

1) Launch integration tests
```bash
go test ./test... -v -count=1
```

> Required real connection with Lumina REST API
