# server

`server` is a small Gin-based Go server prototype.

## Features

- Loads local configuration from `config.json`.
- Defines a health-check endpoint at `GET /ping`.
- Includes placeholder database connection code under `mysql/`.

## Requirements

- Go 1.23 or newer

## Setup

```bash
go mod download
```

Create a local `config.json` before running the server. Keep real credentials out of version control.

## Run

```bash
go run .
```

The server listens on `127.0.0.1:9080`.

## API

```http
GET http://127.0.0.1:9080/ping
```

Expected response:

```text
pong
```
