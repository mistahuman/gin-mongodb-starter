# gin-mongodb-starter — Claude Code context

Minimal Gin + MongoDB API starter. Serves on `:8000`.

## Commands

```bash
make help
make install    # download and tidy dependencies
make dev        # development server
make test
make build      # Docker image
make run        # run via Docker
make mongo      # local MongoDB container
make mongo-stop
```

## Layout

```
app/config/     environment and app configuration
app/models/     MongoDB document structs
app/schemas/    request/response DTOs
app/handlers/   Gin route handlers
main.go         entrypoint
```

## Environment

`MONGO_URI`, `MONGO_DB`, `APP_NAME`, `APP_VERSION` — see `env.sample`.
