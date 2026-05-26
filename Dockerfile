# ---------- BUILD STAGE ----------
FROM golang:1.25-alpine AS builder

WORKDIR /app

RUN apk update && apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO_ENABLED=0 karena modernc.org/sqlite adalah pure Go (tidak butuh CGO)
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o stock-alert-bot ./cmd/bot/main.go

# ---------- RUNTIME STAGE ----------
FROM alpine:3.21

WORKDIR /app

# tzdata untuk timezone Asia/Jakarta, ca-certificates untuk HTTPS ke Yahoo Finance & Telegram
RUN apk --no-cache add ca-certificates tzdata

# Direktori untuk SQLite database — di-mount sebagai Docker volume agar data persisten
RUN mkdir -p /data

COPY --from=builder /app/stock-alert-bot .

EXPOSE 8080

CMD ["./stock-alert-bot"]
