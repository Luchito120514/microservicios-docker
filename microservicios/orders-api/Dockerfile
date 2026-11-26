FROM golang:1.22-alpine AS build
WORKDIR /app
COPY . .
RUN go mod tidy && CGO_ENABLED=0 go build -o app .

FROM alpine
WORKDIR /app
COPY --from=build /app/app .
EXPOSE 8002
CMD ["./app"]