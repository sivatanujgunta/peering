FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /bin/chitra ./cmd/chitra

FROM alpine:3.19
RUN apk add --no-cache ca-certificates
COPY --from=builder /bin/chitra /bin/chitra
EXPOSE 8080
ENTRYPOINT ["/bin/chitra"]
