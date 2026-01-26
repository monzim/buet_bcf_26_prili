# Build stage
FROM golang:1.25-alpine AS builder

ARG SERVICE

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/service ./services/${SERVICE}/cmd/main.go

# Runtime stage
FROM alpine:3.19

RUN apk add --no-cache ca-certificates wget

WORKDIR /app

COPY --from=builder /app/service .

EXPOSE 8000-8006 9001-9006

CMD ["./service"]
