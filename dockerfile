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

ENV TODO_PORT=7540
ENV TODO_DBFILE=data/scheduler.db
ENV TODO_PASSWORD=""

RUN mkdir data

EXPOSE 7540

CMD ["./todo-app"]