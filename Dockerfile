# Build stage
FROM golang:1.27 AS builder

WORKDIR /app/src

COPY    src/go.mod src/go.sum ./
RUN     go mod download

COPY    src/ ./

RUN     CGO_ENABLED=0 GOOS=linux \
        go build -trimpath -ldflags="-s -w" -o ./server ./cmd/app

# Production stage
# FROM    scratch
FROM    gcr.io/distroless/static-debian13:nonroot

WORKDIR /app

ENV     APP_ENV=prod

# COPY    --from=builder \
#         /etc/ssl/certs/ca-certificates.crt \
#         /etc/ssl/certs/
COPY    --from=builder /app/src/server ./server
COPY    --from=builder /app/src/views ./views

EXPOSE 8080

ENTRYPOINT ["./server"]
