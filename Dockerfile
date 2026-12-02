FROM golang:1.26.4-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY src ./src
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM alpine:3.22
RUN apk --no-cache add ca-certificates && adduser -D -H app
WORKDIR /app
COPY --from=build /out/api ./api
USER app
EXPOSE 8080
ENTRYPOINT ["./api"]
