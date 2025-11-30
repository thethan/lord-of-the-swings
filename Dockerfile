# --- Build stage ---
FROM golang:1.25-alpine AS build

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /golfscore-api ./cmd/api

# --- Runtime stage ---
FROM gcr.io/distroless/base-debian12

WORKDIR /app

COPY --from=build /golfscore-api /app/golfscore-api
COPY --from=build /app/migrations /app/migrations

EXPOSE 8080

ENV HTTP_ADDR=":8080"

ENTRYPOINT ["/app/golfscore-api"]