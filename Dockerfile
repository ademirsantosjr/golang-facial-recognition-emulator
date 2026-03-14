FROM golang:1.25-alpine AS builder

WORKDIR /app

RUN apk add --no-cache gcc musl-dev

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go install github.com/swaggo/swag/cmd/swag@latest && \
    swag init -g cmd/server/main.go -o docs --parseDependency --parseInternal

RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-s -w" -o /controlid-api ./cmd/server

FROM alpine:3.19

RUN apk add --no-cache ca-certificates sqlite && \
    rm -rf /var/cache/apk/*

WORKDIR /app

COPY --from=builder /controlid-api .
COPY --from=builder /app/docs ./docs

EXPOSE 8080

CMD ["./controlid-api", "-latency", "3"]
