# Build stage
FROM golang:1.25.5-alpine AS builder

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /build

COPY . .

RUN go mod download

RUN go build -o gun.go-base.com  ./cmd/server

FROM scratch

COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

COPY ./config /config

COPY --from=builder /build/gun.go-base.com /

ENV TZ=Asia/Ho_Chi_Minh

ENTRYPOINT [ "/gun.go-base.com", "config/local.yaml" ]