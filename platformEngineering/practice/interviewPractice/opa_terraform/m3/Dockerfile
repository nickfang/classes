FROM golang:1.23-alpine AS build
WORKDIR /src
COPY server.go .
RUN go mod init service && CGO_ENABLED=0 go build -o /app .

FROM gcr.io/distroless/static-debian12
COPY --from=build /app /app
ENTRYPOINT ["/app"]
