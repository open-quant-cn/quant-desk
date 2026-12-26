FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY server/go.mod server/go.sum ./
# Download modules directly instead of using an unreachable injected desktop proxy.
RUN HTTP_PROXY= HTTPS_PROXY= ALL_PROXY= \
    http_proxy= https_proxy= all_proxy= \
    go mod download
COPY server/ ./
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -o /out/quant-desk .

FROM alpine:3.23
COPY --from=builder /out/quant-desk /usr/local/bin/quant-desk
WORKDIR /app
RUN mkdir -p /app/data && chown 65532:65532 /app/data
ENV HOME=/app
USER 65532:65532
EXPOSE 3000
ENTRYPOINT ["quant-desk"]
CMD ["serve", "--host", "0.0.0.0"]
