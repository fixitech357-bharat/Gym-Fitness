# Build the Go API binary
FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/journeyfit-api ./cmd/api

# Runtime image
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=build /out/journeyfit-api /app/journeyfit-api
RUN mkdir -p /app/uploads/logos
ENV APP_ENV=production \
    HOST=0.0.0.0 \
    PORT=8080 \
    AUTO_MIGRATE=true \
    COOKIE_SECURE=true \
    UPLOAD_DIR=/app/uploads
EXPOSE 8080
CMD ["/app/journeyfit-api"]
