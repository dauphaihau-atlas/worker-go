FROM golang:1.22-alpine AS build

WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN go build -o /out/worker-go ./cmd/server

FROM alpine:3.20

WORKDIR /app
COPY --from=build /out/worker-go /app/worker-go

EXPOSE 8080
CMD ["/app/worker-go"]
