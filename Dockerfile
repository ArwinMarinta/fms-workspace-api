# ========================================
# Stage 1: Build Application
# ========================================
ARG GO_VERSION=1.26

FROM golang:${GO_VERSION}-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./

RUN go mod download

COPY . .

ARG GO_BUILD_PATH=.

RUN CGO_ENABLED=0 go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /app/bin/fms-workspace-api \
    "$GO_BUILD_PATH"

# ========================================
# Stage 2: Production
# ========================================
FROM alpine:3.22 AS production

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata

RUN addgroup -S app && adduser -S -G app app

COPY --from=builder /app/bin/fms-workspace-api ./fms-workspace-api

ENV TZ=Asia/Makassar

USER app

EXPOSE 8080

ENTRYPOINT ["./fms-workspace-api"]