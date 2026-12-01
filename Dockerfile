# syntax=docker/dockerfile:1
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/crawl-ready ./cmd/crawl-ready \
 && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/fixtureserve ./tools/fixtureserve

# The fixture site, for `docker compose up` and local trials.
FROM gcr.io/distroless/static-debian12:nonroot AS fixture
COPY --from=build /out/fixtureserve /fixtureserve
COPY testdata/sites /testdata/sites
WORKDIR /
ENTRYPOINT ["/fixtureserve", "-addr", "0.0.0.0:8080"]

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/crawl-ready /crawl-ready
ENTRYPOINT ["/crawl-ready"]
