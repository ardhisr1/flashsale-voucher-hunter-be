FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY ./application ./application
COPY ./cmd ./cmd
COPY ./delivery ./delivery
COPY ./domain ./domain
COPY ./infrastructure ./infrastructure
COPY ./migrations ./migrations
COPY ./pkg ./pkg
COPY ./proto ./proto
COPY ./test ./test

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/app ./cmd/app

FROM alpine:3.21

WORKDIR /app

COPY --from=builder /app/app .

EXPOSE 8080

CMD ["./app"]
