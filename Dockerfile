FROM golang:1.22.2 AS builder

WORKDIR /groupie-tracker

COPY go.mod .
COPY main.go .

RUN CGO_ENABLED=0 GOOS=linux go build -o server .

FROM alpine:latest

WORKDIR /groupie-tracker

COPY --from=builder /groupie-tracker/server .

COPY static ./static

COPY templates ./templates

EXPOSE 5090

CMD ["./server"]
