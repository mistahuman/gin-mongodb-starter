# gin-mongodb-starter
![Go](https://img.shields.io/badge/Go-1.23-brightgreen.svg?style=flat-square)
![Gin](https://img.shields.io/badge/Gin-1.10-brightgreen.svg?style=flat-square)
![MongoDB](https://img.shields.io/badge/MongoDB-latest-brightgreen.svg?style=flat-square)

## Introduction
A minimal backend starter for building APIs with [Gin](https://gin-gonic.com/), [mongo-driver](https://www.mongodb.com/docs/drivers/go/), and [MongoDB](https://www.mongodb.com/).

## Project structure
```
app/
├── config/     # Environment and app configuration
├── models/     # MongoDB document structs
├── schemas/    # Request/response DTOs
└── handlers/   # Gin route handlers
main.go         # App entrypoint
```

## Prerequisites
- Go 1.23+
- make
- A MongoDB instance (local or [MongoDB Atlas](https://www.mongodb.com/atlas))

## Installation
1. Copy and fill in the environment file:
   ```sh
   cp env.sample .env
   ```
   Set `MONGO_URI`, `MONGO_DB`, `APP_NAME`, and `APP_VERSION`.

2. Download dependencies:
   ```sh
   make install
   ```

## Getting Started

Available make commands:
```sh
make help       # list all commands
make install    # download and tidy Go dependencies
make dev        # run development server
make test       # run tests
make build      # build Docker image
make run        # run app via Docker
make mongo      # start a local MongoDB container
make mongo-stop # stop the local MongoDB container
```

### Run locally
```sh
make mongo   # if you need a local MongoDB
make dev
```
API available at `http://localhost:8000` — docs at `http://localhost:8000/swagger/index.html` (if swagger is configured).

### Run with Docker
```sh
make build
make run
```

## Tests
```sh
make test
```
