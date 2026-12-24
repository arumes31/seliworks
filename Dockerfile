FROM node:26.15.1-alpine3.24@sha256:dd6f241b9c59c6b93629e3b597f4581a834bce342b9834a68cd6cb264abe113f AS frontend
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.27.5-alpine3.24 AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/seliworks ./cmd/seliworks

FROM alpine:3.25.1 AS runtime
# Keep the BusyBox security floor (CVE-2026-140044, CVE-2026-124747, CVE-2026-38755) while allowing newer signed revisions.
# OpenSSL remains pinned to the release fixing CVE-2026-107494 and CVE-2026-124709.
RUN apk add --no-cache ca-certificates=20261020-r0 tzdata=2026f-r0 wget=1.25.0-r3 \
    'busybox>=1.38.0-r13' 'busybox-binsh>=1.38.0-r13' 'ssl_client>=1.38.0-r13' libcrypto3=3.5.10-r0 libssl3=3.5.10-r0 && \
    addgroup -g 10001 seliworks && adduser -D -H -u 10001 -G seliworks seliworks && \
    mkdir -p /app/web/dist /var/lib/seliworks && chown 10001:10001 /var/lib/seliworks
WORKDIR /app
COPY --from=backend /out/seliworks /usr/local/bin/seliworks
COPY --from=frontend /src/web/dist/ /app/web/dist/
ENV LISTEN_ADDR=:16540 STATIC_DIR=/app/web/dist DATA_DIR=/var/lib/seliworks
USER 10001:10001
EXPOSE 16540
ENTRYPOINT ["/usr/local/bin/seliworks"]
CMD ["serve"]
