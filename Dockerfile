FROM node:22-bookworm AS frontend

WORKDIR /src
COPY web/package.json web/package-lock.json ./web/
RUN cd web && npm ci --include=dev
COPY web ./web
COPY internal/webui ./internal/webui
RUN cd web && npm run build

FROM golang:1.27-bookworm AS build

WORKDIR /src
COPY go.mod ./
COPY . .
COPY --from=frontend /src/internal/webui/dist ./internal/webui/dist
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/bot ./cmd/bot
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/web ./cmd/web

FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app
COPY --from=build /out/bot /app/bot
COPY --from=build /out/web /app/web

USER nonroot:nonroot
ENTRYPOINT ["/app/bot"]
