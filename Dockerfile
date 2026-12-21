FROM golang:1.27.5-alpine AS builder
WORKDIR /workspace
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o webhook -ldflags '-w -s' .

FROM alpine:3.25
RUN apk add --no-cache ca-certificates
COPY --from=builder /workspace/webhook /usr/local/bin/webhook
ENTRYPOINT ["webhook"]
