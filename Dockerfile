FROM golang:1.26-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /payrool-server ./cmd/server

FROM alpine:3.20

RUN apk add --no-cache ca-certificates wget
WORKDIR /app
RUN mkdir -p /data

COPY --from=builder /payrool-server /app/payrool-server

ENV PORT=8080
ENV PAYROOL_DB_PATH=/data/payrool.db

EXPOSE 8080

HEALTHCHECK --interval=15s --timeout=5s --retries=3 CMD wget -qO- http://localhost:8080/health || exit 1

CMD ["/app/payrool-server"]
