FROM golang:alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . ./
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o scheduler ./

FROM ubuntu:latest AS task
WORKDIR /app
COPY --from=builder /app/web ./web
COPY --from=builder /app/task ./scheduler
ENV TODO_PORT=7540
ENV TODO_DBFILE=/app/scheduler.db
ENV TODO_PASSWORD=
EXPOSE 7540
ENTRYPOINT ["./task"]
