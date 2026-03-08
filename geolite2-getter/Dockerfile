FROM docker.io/library/golang:1.26-alpine AS builder

WORKDIR /build

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o geolite2-getter .

FROM docker.io/library/alpine:3.20

RUN apk add --no-cache ca-certificates

RUN adduser -D -u 1000 appuser

WORKDIR /app

COPY --from=builder /build/geolite2-getter .

RUN mkdir -p db && chown -R appuser:appuser /app

USER appuser

ENTRYPOINT ["./geolite2-getter"]