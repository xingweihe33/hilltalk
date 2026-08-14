FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/hilltalk ./cmd/server && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate

FROM alpine:3.23
RUN apk add --no-cache ca-certificates tzdata && addgroup -S hilltalk && adduser -S hilltalk -G hilltalk
WORKDIR /app
COPY --from=build /out/hilltalk /app/hilltalk
COPY --from=build /out/migrate /app/migrate
COPY migrations /app/migrations
USER hilltalk
EXPOSE 8080
ENTRYPOINT ["/app/hilltalk"]
