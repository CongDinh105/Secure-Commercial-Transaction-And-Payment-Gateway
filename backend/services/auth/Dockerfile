FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/auth-service ./cmd/auth-service

FROM alpine:3.21
RUN adduser -D -H app
COPY --from=build /out/auth-service /usr/local/bin/auth-service
USER app
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/auth-service"]
