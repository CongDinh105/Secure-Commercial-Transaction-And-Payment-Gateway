FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/payment-service ./cmd/payment-service

FROM alpine:3.21
RUN adduser -D -H app
COPY --from=build /out/payment-service /usr/local/bin/payment-service
USER app
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/payment-service"]
