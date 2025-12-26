
# Integration Platform Starter (LOCKED ARCHITECTURE)

This repository is a **clean starting point** for an enterprise Integration API platform.

## Architecture (LOCKED)
- Go = API EDGE / Gateway (Auth, Rate limit, Route guard)
- FastAPI = Processing Service (Business, Mapping, Audit, Queue)
- Redis = Queue
- Postgres = Audit Log DB
- Docker Compose = Single runtime

## Public Access
- ONLY Go Gateway is exposed
- FastAPI is internal only

## Ports
- Gateway: 8080
- Processing: 8000 (internal)
- Redis: 6379
- Postgres: 5432
