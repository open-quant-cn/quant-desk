FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -o /out/quant-desk .

FROM alpine:3.23
COPY --from=builder /out/quant-desk /usr/local/bin/quant-desk
USER 65532:65532
EXPOSE 3000
ENTRYPOINT ["quant-desk"]
CMD ["serve", "--host", "0.0.0.0"]
