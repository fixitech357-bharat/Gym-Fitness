# Build the Go binaries (API, migrations, seed)
FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/journeyfit-api ./cmd/api \
 && CGO_ENABLED=0 GOOS=linux go build -o /out/journeyfit-migrate ./cmd/migrate \
 && CGO_ENABLED=0 GOOS=linux go build -o /out/journeyfit-seed ./cmd/seed

# Runtime image
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=build /out/journeyfit-api /app/journeyfit-api
COPY --from=build /out/journeyfit-migrate /app/journeyfit-migrate
COPY --from=build /out/journeyfit-seed /app/journeyfit-seed
COPY docker-entrypoint.sh /app/docker-entrypoint.sh
RUN chmod +x /app/docker-entrypoint.sh && mkdir -p /app/uploads/logos
ENV APP_ENV=production \
    HOST=0.0.0.0 \
    PORT=8080 \
    AUTO_MIGRATE=true \
    AUTO_SEED=false \
    COOKIE_SECURE=true \
    UPLOAD_DIR=/app/uploads
EXPOSE 8080
CMD ["/app/docker-entrypoint.sh"]
