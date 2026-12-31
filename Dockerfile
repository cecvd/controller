FROM golang:1.27-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY cmd/ ./cmd/
COPY internal/ ./internal/

RUN CGO_ENABLED=0 GOOS=linux go build -o /out/controller ./cmd/controller

FROM alpine:3.21

WORKDIR /app
COPY --from=builder /out/controller /app/controller

ENV PORT=8100
EXPOSE 8100

CMD ["/app/controller"]
