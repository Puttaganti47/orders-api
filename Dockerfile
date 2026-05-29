# ---- Build stage ----
FROM golang:1.22-alpine AS build

WORKDIR /app

# Copy module files first so dependency download is cached.
COPY go.mod ./
RUN go mod download

# Copy source and build a static binary.
COPY *.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -o orders-api .

# ---- Run stage ----
FROM alpine:3.20

WORKDIR /app
COPY --from=build /app/orders-api .

EXPOSE 8080

# Override at runtime: docker run -e API_KEY=... -e PORT=...
ENV API_KEY=dev-secret-key
ENV PORT=8080

ENTRYPOINT ["./orders-api"]
