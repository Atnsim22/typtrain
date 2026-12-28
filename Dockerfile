# ---------- Stage 1: builder ----------
FROM golang:1.25-bookworm AS builder

WORKDIR /src

# кэш зависимостей
COPY go.mod go.sum ./
RUN go mod download

# исходники
COPY . .

# сборка (CGO выключен — oto v3.5+ pure-Go PulseAudio)
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/typtrain .

# ---------- Stage 2: runtime ----------
FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
        alsa-utils \
        libasound2-plugins \
        ca-certificates \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=builder /out/typtrain /app/typtrain
COPY assets /app/assets

# пользователь без root
RUN useradd -m -u 1000 appuser && chown -R appuser:appuser /app
USER appuser

ENTRYPOINT ["/app/typtrain"]
