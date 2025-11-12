FROM golang:1.22.7-alpine3.20 AS build
WORKDIR /app
COPY . .
RUN apk add --no-cache git
RUN go build -o server ./cmd/server

FROM alpine:3.20.8
WORKDIR /app
ENV PORT=8080
COPY --from=build /app/server /app/server
RUN mkdir -p /app/data
RUN adduser -D -u 10001 appuser \
 && apk --no-cache upgrade \
 && apk add --no-cache ca-certificates tzdata
USER appuser
EXPOSE 8080
CMD ["/app/server"]