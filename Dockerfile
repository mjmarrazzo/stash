# syntax=docker/dockerfile:1

FROM node:24-alpine AS frontend
WORKDIR /src/frontend
RUN corepack enable && corepack prepare pnpm@10.27.0 --activate
COPY frontend/package.json frontend/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY frontend/ ./
RUN pnpm build

FROM golang:1.25-alpine AS backend
WORKDIR /src
RUN apk add --no-cache ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY backend/ ./backend/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/stash ./backend/cmd/stash

FROM alpine:3.22
RUN apk add --no-cache ca-certificates wget \
  && addgroup -S stash \
  && adduser -S stash -G stash \
  && mkdir -p /data /app/frontend/build \
  && chown -R stash:stash /data /app
COPY --from=backend /out/stash /app/stash
COPY --from=frontend /src/frontend/build /app/frontend/build
USER stash
WORKDIR /app
ENV STASH_ADDR=:8080
ENV STASH_DATA_DIR=/data
EXPOSE 8080
VOLUME ["/data"]
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s CMD wget -qO- http://127.0.0.1:8080/healthz || exit 1
ENTRYPOINT ["/app/stash"]

