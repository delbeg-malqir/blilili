# syntax=docker/dockerfile:1

FROM node:22-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
RUN WEB_OUT=/out npm run build

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
COPY --from=web /out/. /src/internal/web/static/
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.buildVersion=${VERSION}" -o /out/deadlock-coach .

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app && adduser -S -G app -u 10001 app \
    && mkdir -p /data && chown app:app /data
WORKDIR /app
COPY --from=build /out/deadlock-coach /app/deadlock-coach
ENV ADDR=:8080 \
    DATA_DIR=/data \
    ART_MODE=full
EXPOSE 8080
USER app
VOLUME ["/data"]
HEALTHCHECK --interval=30s --timeout=4s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/healthz || exit 1
ENTRYPOINT ["/app/deadlock-coach"]
