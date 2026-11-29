FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/user-service ./cmd/user-service

FROM alpine:3.21
RUN adduser -D -H app
COPY --from=build /out/user-service /usr/local/bin/user-service
USER app
EXPOSE 8080 9090
ENTRYPOINT ["/usr/local/bin/user-service"]
