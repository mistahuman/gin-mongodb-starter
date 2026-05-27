FROM golang:1.23-alpine AS builder

WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o gin-mongodb-starter .

FROM alpine:latest
WORKDIR /app
COPY --from=builder /build/gin-mongodb-starter .
EXPOSE 8000
CMD ["./gin-mongodb-starter"]
