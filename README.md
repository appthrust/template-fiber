# Fiber API Template

Minimal AppThrust template for Fiber API.

## Local development

```bash
go run .
```

## Docker

```bash
docker build -t fiber-api .
docker run --rm -p 8080:8080 fiber-api
```

Health check:

```bash
curl http://localhost:8080/healthz
```
