FROM golang:1.22-alpine AS build

WORKDIR /app
COPY . .

RUN go mod download
RUN go build -o /app/bin/server ./cmd/server

FROM alpine:3.19
RUN apk add --no-cache ca-certificates
RUN adduser -D -H -u 10001 app
USER app

COPY --from=build /app/bin/server /server

EXPOSE 8080
ENTRYPOINT ["/server"]
