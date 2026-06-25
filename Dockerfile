FROM golang:alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . ./
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o scheduler ./

FROM alpine:latest AS scheduler
WORKDIR /app
COPY --from=builder /app/web ./web
COPY --from=builder /app/scheduler ./scheduler
ENV TODO_DBFILE=/app/scheduler.db

EXPOSE 7540
ENTRYPOINT ["./scheduler"]
