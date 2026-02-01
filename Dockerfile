FROM golang:1.24.0 AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ENV CGO_ENABLED=0
ENV GOOS=linux
ENV GOARCH=amd64

RUN go build -trimpath -ldflags="-s -w" -o /out/app ./cmd/dntp2

FROM alpine:3.23 AS production
RUN apk add --no-cache ca-certificates

WORKDIR /app
COPY --from=builder /out/app ./app

EXPOSE 18889
CMD ["./app"]
