FROM golang:1.24.0 as builder

# Define build env
ENV GOOS linux

# Add a work directory
WORKDIR /app

COPY . .
RUN go mod download

# Build app
RUN go build -ldflags "-linkmode external -extldflags -static" -o app cmd/dntp2/main.go

FROM alpine:3.23 as production

# Add certificates
RUN apk add --no-cache ca-certificates

# Copy built binary from builder
COPY --from=builder app .

# Exec built binary
CMD ./app

EXPOSE 18889