FROM golang:1.24-alpine AS build
WORKDIR /app
COPY . .
RUN go mod tidy
RUN go build -o order-service ./cmd

FROM alpine:latest
WORKDIR /app
COPY --from=build /app/order-service .
EXPOSE 50052
CMD ["./order-service"]