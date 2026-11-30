# distributed-job-queue

A small background job system in Go. The first version uses PostgreSQL as the durable queue and runs work in independent worker processes.

The design assumes a job can run more than once. Handlers must be idempotent, retries use backoff, and a worker crash must not leave a job stuck forever.

## Current state

The API accepts jobs and stores them in PostgreSQL. Workers and job execution are not implemented yet.

## Start PostgreSQL

```sh
docker compose up -d postgres
```

The local database is available at `localhost:5432` with database and user `jobs` and password `jobs`. On first startup, PostgreSQL applies the SQL files in `migrations`. Stop it with `docker compose down`; the database volume is kept between runs.

## Run the API

Requires Go 1.25 or newer.

```sh
go run ./cmd/api
```

The server listens on `:8080` by default. Set `api_addr` to change the address and `database_url` to change the PostgreSQL connection. `GET /healthz` returns `204`.

`POST /jobs` accepts a JSON object with `type` and `payload` fields and returns the created job.
