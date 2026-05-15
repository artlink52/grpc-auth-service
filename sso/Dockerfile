FROM golang:1.22-alpine AS builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=1 GOOS=linux go build -o /app/sso ./cmd/sso
RUN CGO_ENABLED=1 GOOS=linux go build -o /app/migrator ./cmd/migrator

FROM alpine:3.20

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=builder /app/sso .
COPY --from=builder /app/migrator .
COPY config/ ./config/
COPY migrations/ ./migrations/

EXPOSE 44044

CMD ["./sso", "--config", "./config/docker.yaml"]