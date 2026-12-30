# syntax=docker/dockerfile:1.7

# IAPro Nexus — Docker compatibility layer (CLI + web headless).
# No Wails/desktop. Provider auth/history live on host mounts (host-parity).

FROM golang:1.26.12-bookworm AS go-toolchain

FROM oven/bun:1.3.9 AS web
# Allow credential-free postinstall using the verified public Go module.
COPY --from=go-toolchain /usr/local/go /usr/local/go
COPY --from=go-toolchain /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
ENV PATH="/usr/local/go/bin:${PATH}" GOWORK=off
WORKDIR /src
COPY web ./web
COPY internal/control/web/embedded/.keep ./internal/control/web/embedded/.keep
WORKDIR /src/web
RUN bun install --frozen-lockfile && bun run build

FROM go-toolchain AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/internal/control/web/embedded ./internal/control/web/embedded
ENV CGO_ENABLED=0
RUN go build -ldflags="-s -w" -o /out/nexus ./cmd/nexus

# Painel de contas para servidor (deploy/manager). Só é construído com
# `--target manager`; o build padrão continua terminando no estágio runtime.
# Versões fixas e com hash: um CLI que não instala ou não responde quebra o build.
FROM caddy:2.11.9 AS caddy

FROM node:22-bookworm-slim AS manager
ARG CLAUDE_VERSION=2.1.358
ARG CODEX_VERSION=0.180.0
ARG OPENCODE_VERSION=1.19.6
ARG CURSOR_VERSION=2026.12.29-c9d2c23
ARG CURSOR_SHA256=64a6693919b85003f8af5da9485cd2e6ab1c1ded45f8ba72fa29eee65bebcf56
ARG AGY_BUILD=1.6.6-5246849309868032
ARG AGY_SHA512=c094bc26f28e5fe1808ad9dc68362cb1e3d3baa02ddbc7431da85aee76a240887556cb34f412810cc953851b32e5cb9667013795d574b1bcfbb637c89f49c96a
RUN apt-get update \
  && apt-get install -y --no-install-recommends bash ca-certificates curl git jq procps sqlite3 \
  && rm -rf /var/lib/apt/lists/*
RUN npm install -g --no-fund --no-audit \
      "@anthropic-ai/claude-code@${CLAUDE_VERSION}" \
      "@openai/codex@${CODEX_VERSION}" \
      "opencode-ai@${OPENCODE_VERSION}" \
  && npm cache clean --force
RUN set -eu; \
  curl -fsSL -o /tmp/cursor.tgz "https://downloads.cursor.com/lab/${CURSOR_VERSION}/linux/x64/agent-cli-package.tar.gz"; \
  echo "${CURSOR_SHA256}  /tmp/cursor.tgz" | sha256sum -c -; \
  mkdir -p /opt/cursor-agent; \
  tar --strip-components=1 --no-same-owner -xzf /tmp/cursor.tgz -C /opt/cursor-agent; \
  ln -s /opt/cursor-agent/cursor-agent /usr/local/bin/cursor-agent; \
  curl -fsSL -o /tmp/agy.tgz "https://storage.googleapis.com/antigravity-public/antigravity-cli/${AGY_BUILD}/linux-x64/cli_linux_x64.tar.gz"; \
  echo "${AGY_SHA512}  /tmp/agy.tgz" | sha512sum -c -; \
  tar --no-same-owner -xzf /tmp/agy.tgz -C /tmp antigravity; \
  install -m 755 /tmp/antigravity /usr/local/bin/agy; \
  chmod -R a+rX /opt/cursor-agent; \
  rm -f /tmp/cursor.tgz /tmp/agy.tgz /tmp/antigravity

COPY --from=caddy /usr/bin/caddy /usr/local/bin/caddy
COPY --from=build /out/nexus /usr/local/bin/nexus
COPY deploy/manager/Caddyfile /etc/nexus-manager/Caddyfile
COPY --chmod=755 deploy/manager/start.sh /usr/local/bin/nexus-manager-start
COPY --chmod=755 deploy/manager/healthcheck.sh /usr/local/bin/nexus-manager-health
COPY --chmod=755 deploy/manager/enable-collection.sh /usr/local/bin/enable-collection
RUN install -d -o 1000 -g 1000 -m 700 /data

ENV HOME=/data \
    NEXUS_DOCKER=1 \
    NEXUS_HUD_SPAWN=0 \
    NEXUS_REMOTE_CONNECT_SDK=0
USER 1000:1000
WORKDIR /data
RUN set -eu; export HOME="$(mktemp -d)"; \
  for cli in claude codex opencode cursor-agent agy; do \
    printf '%s: ' "$cli"; timeout 60 "$cli" --version; \
  done; \
  nexus version; caddy version; rm -rf "$HOME"
EXPOSE 13000
ENTRYPOINT ["/usr/local/bin/nexus-manager-start"]
HEALTHCHECK --interval=30s --timeout=10s --start-period=90s --retries=3 \
  CMD ["/usr/local/bin/nexus-manager-health"]

FROM debian:bookworm-slim AS runtime
RUN apt-get update \
  && apt-get install -y --no-install-recommends ca-certificates curl git jq ca-certificates \
  && rm -rf /var/lib/apt/lists/*

# Optional provider CLIs without credentials (bins only). Host PATH wins under host-parity.
# Failures are ignored so image builds succeed when a registry package rename occurs;
# host-parity remains the supported auth path.
ARG WITH_PROVIDER_CLIS=1
RUN if [ "$WITH_PROVIDER_CLIS" = "1" ]; then \
      apt-get update \
      && apt-get install -y --no-install-recommends nodejs npm \
      && npm install -g @anthropic-ai/claude-code 2>/dev/null || true \
      && npm install -g @google/gemini-cli 2>/dev/null || true \
      && npm install -g @openai/codex 2>/dev/null || true \
      && (curl -fsSL https://opencode.ai/install | bash) 2>/dev/null || true \
      && rm -rf /var/lib/apt/lists/*; \
    fi

COPY --from=build /out/nexus /usr/local/bin/nexus
COPY docker/entrypoint.sh /usr/local/bin/nexus-entrypoint
RUN chmod +x /usr/local/bin/nexus /usr/local/bin/nexus-entrypoint \
  && ln -sf /usr/local/bin/nexus /usr/local/bin/ai

ENV NEXUS_DOCKER=1 \
    NEXUS_COMPAT_DOCKER=1 \
    HOST_BIND_ADDRESS=127.0.0.1

USER 1000:1000
WORKDIR /workspace
EXPOSE 7420
ENTRYPOINT ["/usr/local/bin/nexus-entrypoint"]
CMD ["web", "--no-open", "--addr", "0.0.0.0:7420"]

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD nexus version || exit 1
