# ---- build stage ----
FROM golang:1.25-alpine AS build
RUN apk add --no-cache gcc musl-dev

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -o app ./cmd/server

# ---- runtime stage ----
FROM alpine:3.19

RUN apk add --no-cache ca-certificates sqlite

WORKDIR /app
COPY --from=build /app/app /app/app

EXPOSE 8080

CMD ["./app"]