# Remi — single static binary (web UI embedded) on a scratch image.
# Stage 1 builds the front, stage 2 compiles the server embedding it,
# stage 3 ships only the binary, CA certificates and an empty /data.

# --- 1. Front (Vue + Vite) → remi-server/web ---------------------------------
FROM node:24-slim AS web
RUN corepack enable
WORKDIR /app/remi-web
# Manifest + lockfile first: cacheable dependency layer.
COPY remi-web/package.json remi-web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY remi-web/ ./
RUN mkdir -p ../remi-server/web && pnpm build

# --- 2. Server (Go, pure-Go SQLite: no CGO) ---------------------------------
FROM golang:1.27-alpine AS server
WORKDIR /app/remi-server
COPY remi-server/go.mod remi-server/go.sum ./
RUN go mod download
COPY remi-server/ ./
COPY --from=web /app/remi-server/web ./web
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/remi . \
    && mkdir -p /out/data

# --- 3. Runtime ---------------------------------------------------------------
FROM scratch
# TLS roots for Telegram / SMTP / CallMeBot. Zoneinfo is embedded in the binary.
COPY --from=server /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=server /out/remi /remi
# Owned by the runtime user so a fresh named volume inherits writable perms.
COPY --from=server --chown=65532:65532 /out/data /data
USER 65532:65532
ENV REMI_DB_PATH=/data/remi.db \
    REMI_PORT=8000
VOLUME /data
EXPOSE 8000
# No curl in scratch: the binary checks itself.
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s CMD ["/remi", "healthcheck"]
ENTRYPOINT ["/remi"]
