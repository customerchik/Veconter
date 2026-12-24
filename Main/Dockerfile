FROM golang:1.25.10-alpine AS builder

WORKDIR /main

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o web ./cmd/web

FROM alpine:latest

WORKDIR /main

COPY --from=builder /main/web .
COPY --from=builder /main/static ./static
COPY --from=builder /main/templates ./templates

EXPOSE 443

CMD ["./web"]