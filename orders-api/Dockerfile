FROM golang:1.23-bookworm AS build
WORKDIR /app
COPY go.mod .
COPY main.go .
RUN go mod tidy && CGO_ENABLED=0 go build -o orders-api .

FROM debian:bookworm-slim
WORKDIR /app
COPY --from=build /app/orders-api .
RUN mkdir -p /app/data
EXPOSE 8002
CMD ["./orders-api"]