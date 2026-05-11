FROM golang:alpine AS builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /todo-app main.go

FROM alpine:latest
RUN apk add --no-cache tzdata

WORKDIR /app

COPY --from=builder /todo-app .
COPY --from=builder /app/web ./web

RUN mkdir data

CMD ["./todo-app"]