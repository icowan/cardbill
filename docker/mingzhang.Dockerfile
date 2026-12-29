FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS builder

ARG TARGETOS
ARG TARGETARCH

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /src

ENV GOPROXY=https://proxy.golang.org,direct

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build \
    -ldflags="-s -w" \
    -o /out/mingzhang ./cmd/mingzhang

FROM --platform=$TARGETPLATFORM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata && \
    addgroup -S app && adduser -S app -G app

WORKDIR /app

COPY --from=builder /out/mingzhang /app/mingzhang

RUN mkdir -p /app/storage && chown -R app:app /app

USER app

EXPOSE 8080

ENV HTTP_ADDR=:8080 \
    ENV=production \
    DATABASE_DRIVER=postgres

ENTRYPOINT ["/app/mingzhang"]
CMD ["serve"]
