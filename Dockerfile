FROM --platform=$BUILDPLATFORM node:26-slim AS web
WORKDIR /web
RUN npm install -g pnpm@12.31.0
COPY web/package.json web/pnpm-lock.yaml web/pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm build

# Compiled on the building machine, for the target architecture.
FROM --platform=$BUILDPLATFORM golang:1.27.5 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY web/embed.go ./web/
COPY --from=web /web/dist ./web/dist
ARG TARGETOS TARGETARCH VERSION=dev
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w -X main.version=$VERSION" -o /blobgate ./cmd/blobgate && mkdir /data

FROM scratch
LABEL org.opencontainers.image.source=https://github.com/lehenna/blobgate \
      org.opencontainers.image.description="A gate between your applications and your S3 storage" \
      org.opencontainers.image.licenses=MIT
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /blobgate /blobgate
COPY --from=build --chown=65532:65532 --chmod=700 /data /data
USER 65532:65532
# Inside the container it listens on everything; the deployment decides what is exposed.
ENV BLOBGATE_PANEL_ADDR=0.0.0.0:2562 BLOBGATE_API_ADDR=0.0.0.0:2563 BLOBGATE_CDN_ADDR=0.0.0.0:2564 BLOBGATE_DATA_DIR=/data
VOLUME /data
EXPOSE 2562 2563 2564
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s CMD ["/blobgate", "healthcheck"]
ENTRYPOINT ["/blobgate"]
CMD ["serve"]
