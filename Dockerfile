FROM node:18-alpine AS frontend
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend ./
RUN npm run build

FROM golang:1.26-alpine AS backend
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOEXPERIMENT=none go build -buildvcs=false -trimpath -ldflags='-s -w' -o /plexio ./cmd/plexio

FROM alpine:3.22
RUN adduser -D -H -u 10001 plexio
WORKDIR /app
COPY --from=backend /plexio /app/plexio
COPY --from=frontend /src/frontend/dist /app/frontend
ENV LISTEN_ADDR=:80 STATIC_DIR=/app/frontend
USER plexio
EXPOSE 80
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 CMD wget -qO- http://127.0.0.1/healthz >/dev/null || exit 1
ENTRYPOINT ["/app/plexio"]
