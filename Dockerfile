FROM golang:1.19-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o server .

FROM alpine:3.17
COPY --from=builder /app/server /server
ENTRYPOINT ["/server"]
