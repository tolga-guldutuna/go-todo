FROM golang:1.27.5-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/go-todo ./cmd/api

FROM alpine:3.25
RUN apk add --no-cache ca-certificates && addgroup -S app && adduser -S -G app app
COPY --from=build /out/go-todo /usr/local/bin/go-todo
USER app
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/go-todo"]
