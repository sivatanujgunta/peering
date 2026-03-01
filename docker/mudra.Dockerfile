FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /bin/mudra ./cmd/mudra

FROM alpine:3.19
RUN apk add --no-cache ca-certificates ffmpeg ttf-dejavu fontconfig && fc-cache -f
COPY --from=builder /bin/mudra /bin/mudra
EXPOSE 8081
ENTRYPOINT ["/bin/mudra"]
