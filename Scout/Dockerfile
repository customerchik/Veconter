FROM golang:1.25.10-alpine AS builder

WORKDIR /scout

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o scout ./cmd/scout

FROM alpine:latest

WORKDIR /scout

COPY --from=builder /scout/scout .

EXPOSE 8086

CMD ["./scout"]