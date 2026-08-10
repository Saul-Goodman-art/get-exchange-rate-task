FROM golang:1.25-alpine AS builder

WORKDIR /build

COPY ../go.mod go.sum ./
RUN go mod download && go mod verify

COPY .. .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-w -s" -o app ./cmd/app

FROM alpine:3.20

RUN apk --no-cache add ca-certificates tzdata

RUN addgroup -g 1000 appuser && \
    adduser -D -u 1000 -G appuser appuser

WORKDIR /app

COPY --from=builder /build/app .
COPY --from=builder /build/migrations ./migrations

RUN chown -R appuser:appuser /app
USER appuser

EXPOSE 50051 8080

CMD ["./app"]