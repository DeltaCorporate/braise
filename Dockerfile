# Two programs and nothing else: no shell, no package, no other user than 65532.
FROM --platform=$BUILDPLATFORM node:24-slim AS web
WORKDIR /src/web
RUN npm install --global --no-fund --no-audit pnpm@11.1.2
COPY web/package.json web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY web ./
RUN pnpm build

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS go
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd cmd
COPY internal internal
COPY --from=web /src/internal/webui/dist internal/webui/dist
ARG TARGETOS TARGETARCH VERSION=dev
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath \
      -ldflags "-s -w -X github.com/DeltaCorporate/braise/internal/brand.Version=$VERSION" -o /out/ ./cmd/... \
    && mkdir -m 700 /out/data

FROM scratch
LABEL org.opencontainers.image.source=https://github.com/DeltaCorporate/braise \
      org.opencontainers.image.licenses=MIT
COPY --from=go /out/braise-server /out/braise /
COPY --from=go --chown=65532:65532 /out/data /data
USER 65532:65532
VOLUME /data
EXPOSE 8443
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s CMD ["/braise-server", "health"]
ENTRYPOINT ["/braise-server"]
