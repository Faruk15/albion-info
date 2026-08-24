FROM golang:1.22-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/albion-market-bot ./cmd/bot

FROM alpine:3.20

RUN apk add --no-cache ca-certificates \
	&& addgroup -S app \
	&& adduser -S app -G app \
	&& mkdir -p /app/data \
	&& chown -R app:app /app

WORKDIR /app

COPY --from=build --chown=app:app /out/albion-market-bot /app/albion-market-bot

USER app

ENTRYPOINT ["/app/albion-market-bot"]
