FROM golang:1.26-alpine
WORKDIR /app
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
ENV GOEXPERIMENT=none GOCACHE=/tmp/go-cache
CMD ["go", "run", "./cmd/plexio"]
