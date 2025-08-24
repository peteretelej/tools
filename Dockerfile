FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.work go.work.sum go.mod go.sum ./
COPY paperlog/go.mod paperlog/go.sum ./paperlog/
COPY slack/go.mod slack/go.sum ./slack/
COPY get_secret/go.mod get_secret/go.sum ./get_secret/
COPY active_conn/go.mod active_conn/go.sum ./active_conn/
COPY dumb_daemon/go.mod dumb_daemon/go.sum ./dumb_daemon/

RUN go mod download

COPY . .

RUN mkdir -p /app/bin && \
    for dir in paperlog slack get_secret active_conn dumb_daemon; do \
        if [ -d "$dir" ] && [ -f "$dir/main.go" ]; then \
            echo "Building $dir..."; \
            go build -ldflags="-s -w" -o "/app/bin/$dir" "./$dir"; \
        fi; \
    done

FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

COPY --from=builder /app/bin/* /usr/local/bin/
COPY docker-entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

ENTRYPOINT ["/entrypoint.sh"]