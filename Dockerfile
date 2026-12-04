# Etapa de compilación
FROM golang:1.27.4-alpine AS build

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o /server ./cmd/server

# Imagen final
FROM alpine:3.23

RUN apk add --no-cache ca-certificates \
    && adduser -D -H -u 10001 appuser

WORKDIR /app

COPY --from=build /server /app/server

USER appuser

ENV PORT=8080

EXPOSE 8080

ENTRYPOINT ["/app/server"]
