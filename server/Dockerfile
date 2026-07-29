FROM golang:1.23-alpine AS build
WORKDIR /app

COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal

RUN go build -o /out/server ./cmd/server

FROM alpine:3.20
WORKDIR /app

COPY --from=build /out/server /app/server

EXPOSE 8080
ENTRYPOINT ["/app/server"]
