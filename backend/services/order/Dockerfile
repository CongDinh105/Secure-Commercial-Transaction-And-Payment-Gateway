FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/order-service ./cmd/order-service

FROM alpine:3.21
RUN adduser -D -H app
COPY --from=build /out/order-service /usr/local/bin/order-service
USER app
EXPOSE 8080 9090
ENTRYPOINT ["/usr/local/bin/order-service"]
