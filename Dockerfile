FROM golang:1.23.1-alpine3.20 AS builder

# first go mod download so we get cache
COPY go.mod .
COPY go.sum .
RUN go mod download

# COPY source code as last setup
COPY . .

RUN go build -o /api .

# copy artifacts to have the lightest image possible
FROM alpine:3.20

RUN addgroup -S golang-api && adduser -S -G golang-api golang-api

COPY --from=builder /api /api

ENTRYPOINT ["/api"]

USER golang-api
