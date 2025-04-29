FROM golang:1.24 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o 1337b04rd ./cmd/1337b04rd

FROM debian:bookworm-slim

WORKDIR /app

COPY --from=builder /app/1337b04rd .
COPY --from=builder /app/web/templates ./web/templates
COPY --from=builder /app/web/static ./web/static

EXPOSE 8080

CMD ["./1337b04rd"]