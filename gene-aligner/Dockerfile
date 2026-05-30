FROM golang:1.21-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /app

COPY go.mod go.sum* ./
RUN go mod download || true

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o /bin/scheduler ./cmd/scheduler

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o /bin/worker ./cmd/worker

FROM python:3.11-alpine AS python-deps

RUN pip install --no-cache-dir matplotlib>=3.7.0 seaborn>=0.12.0 numpy>=1.24.0

FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata wget python3 py3-pip

COPY --from=python-deps /usr/local/lib/python3.11/site-packages /usr/local/lib/python3.11/site-packages

COPY --from=builder /bin/scheduler /usr/local/bin/scheduler
COPY --from=builder /bin/worker /usr/local/bin/worker

COPY web/ /app/web/
COPY scripts/ /app/scripts/

RUN mkdir -p /app/data/heatmaps

WORKDIR /app

EXPOSE 8080

CMD ["scheduler"]
