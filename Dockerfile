# Go backend only for Railway
FROM golang:alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o coordinator ./cmd/coordinator
RUN go build -o storage-node ./cmd/storage-node

FROM alpine:latest
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy Go binaries
COPY --from=builder /app/coordinator .
COPY --from=builder /app/storage-node .

EXPOSE 8080
CMD ["./coordinator"]
