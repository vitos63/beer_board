FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o beer_board .

FROM alpine:3.22

WORKDIR /app

COPY --from=builder /app/beer_board .
COPY --from=builder /app/web ./web

ENV GIN_MODE=release

EXPOSE 8080

CMD ["./beer_board"]
