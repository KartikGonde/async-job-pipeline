FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod ./
COPY . .
RUN go mod tidy && CGO_ENABLED=0 go build -o /server ./cmd/server

FROM alpine:3.19

LABEL org.opencontainers.image.source="https://github.com/kartikgonde/async-job-pipeline"
LABEL org.opencontainers.image.description="Async Job Pipeline — Go-based distributed job processing engine"
LABEL org.opencontainers.image.licenses="MIT"

RUN apk add --no-cache ca-certificates
COPY --from=builder /server /server
EXPOSE 8080
CMD ["/server"]
