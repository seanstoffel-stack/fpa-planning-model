FROM golang:1.22-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/plan ./cmd/server

FROM alpine:3.20
RUN apk add --no-cache ca-certificates \
    && adduser -D -u 10001 app \
    && mkdir -p /data \
    && chown app:app /data
WORKDIR /app
COPY --from=build /out/plan /app/plan
USER app
ENV PORT=8741 \
    DATA_DIR=/data
EXPOSE 8741
VOLUME /data
ENTRYPOINT ["/app/plan"]
