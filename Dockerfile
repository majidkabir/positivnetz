# Map page and data for the Lang-Lkw Positivnetz.
# Build: docker build -t positivnetz .   Run: docker run -p 8080:8080 positivnetz

FROM node:22-alpine AS vendor
WORKDIR /v
# MapLibre is bundled so visitors' browsers do not call a CDN.
RUN npm pack maplibre-gl@5.24.1 >/dev/null && tar -xzf maplibre-gl-5.24.1.tgz \
 && mkdir out && cp package/dist/maplibre-gl.js package/dist/maplibre-gl.css package/LICENSE.txt out/

FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
LABEL org.opencontainers.image.source="https://github.com/majidkabir/positivnetz" \
      org.opencontainers.image.description="Open map of Germany's Lang-Lkw Positivnetz" \
      org.opencontainers.image.licenses="MIT AND ODbL-1.0"
WORKDIR /app
COPY --from=build /out/server /app/server
COPY web /app/web
COPY --from=vendor /v/out /app/web/vendor
COPY data /app/data
EXPOSE 8080
USER nonroot
ENTRYPOINT ["/app/server", "-addr", ":8080", "-web", "/app/web", "-data", "/app/data"]
