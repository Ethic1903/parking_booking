FROM golang:1.22-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o parking-app ./cmd/parking_booking

FROM alpine:3.20
WORKDIR /app
COPY --from=build /app/parking-app /app/parking-app
COPY --from=build /app/migrations /app/migrations
COPY --from=build /app/web /app/web
EXPOSE 8080
ENV APP_ADDR=:8080
ENV DB_DSN=postgres://postgres:postgres@db:5432/parking?sslmode=disable
ENV JWT_SECRET=dev-secret-change-me
ENV CORS_ORIGIN=http://localhost:8080
CMD ["/app/parking-app"]
