# Multi-stage build for Go backend + Next.js frontend
FROM node:18-alpine AS web-builder

WORKDIR /app/web
COPY web/package*.json ./
RUN npm ci

COPY web/ ./
RUN npm run build

FROM golang:1.21-alpine AS go-builder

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
COPY --from=go-builder /app/coordinator .
COPY --from=go-builder /app/storage-node .

# Copy Next.js static build
COPY --from=web-builder /app/web/out ./web/out

EXPOSE 8080
CMD ["./coordinator"]
