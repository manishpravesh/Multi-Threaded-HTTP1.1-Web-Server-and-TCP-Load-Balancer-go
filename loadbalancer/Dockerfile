FROM golang:1.23-alpine AS build
WORKDIR /app

COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
COPY loadbalancer/backends.json ./loadbalancer/backends.json

RUN go build -o /out/loadbalancer ./cmd/loadbalancer

FROM alpine:3.20
WORKDIR /app

COPY --from=build /out/loadbalancer /app/loadbalancer
COPY --from=build /app/loadbalancer/backends.json /app/backends.json

EXPOSE 8080
ENTRYPOINT ["/app/loadbalancer"]
