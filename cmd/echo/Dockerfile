# Build from the repo root:
#   docker build -f cmd/echo/Dockerfile -t l7lb-client:dev .

FROM golang:1.24 AS build
WORKDIR /src

# Dependencies first, so Docker can reuse this layer when only the code changes.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /app ./cmd/echo

# Small image without a shell, runs as a non-root user.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /app /app
EXPOSE 8080
ENTRYPOINT ["/app"]
