# gin-mongodb-starter

Minimal backend starter for REST APIs on Gin and MongoDB.

## Stack

Go 1.23 · Gin 1.10 · mongo-driver · MongoDB

## Run

```bash
cp env.sample .env
make install
make mongo       # local MongoDB container, if you need one
make dev         # -> http://localhost:8000
```

Or containerised:

```bash
make build
make run
```

## Configuration

| Var | What |
|---|---|
| `MONGO_URI` | Connection string (local or Atlas) |
| `MONGO_DB` | Database name |
| `APP_NAME` | Application name |
| `APP_VERSION` | Application version |
