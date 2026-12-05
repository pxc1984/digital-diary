# syntax=docker/dockerfile:1
FROM golang:1.26-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/backend . && mkdir -p /out/data

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /out/backend /app/backend
COPY --from=builder --chown=65532:65532 /out/data /data
ENV HOST=0.0.0.0 PORT=8080 DB_TYPE=sqlite DB_DSN=/data/diary.db JWT_TTL=720h
VOLUME /data
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s CMD ["/app/backend", "healthcheck"]
ENTRYPOINT ["/app/backend", "web"]
