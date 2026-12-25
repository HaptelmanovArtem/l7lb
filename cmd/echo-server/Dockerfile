# Build from the repo root:
#   docker build -f cmd/echo-server/Dockerfile -t l7lb-echo:dev .

FROM golang:1.24 AS build
WORKDIR /src

# Only the standard library is used, so there are no modules to download.
COPY go.mod go.sum ./
COPY cmd/echo-server ./cmd/echo-server
RUN CGO_ENABLED=0 go build -o /app ./cmd/echo-server

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /app /app
EXPOSE 8080
ENTRYPOINT ["/app"]
