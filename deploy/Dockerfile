# Stage 1: Builder stage
# Using a specific Go version. Alpine for smaller base image.
FROM golang:1.21-alpine AS builder

# Set the Current Working Directory inside the container
WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download all dependencies. Dependencies will be cached if the go.mod and go.sum files are not changed
ENV GOPROXY https://proxy.golang.org,direct
RUN go mod download
RUN go mod verify

# Copy the source code into the container
COPY . .

# Build the Go app
# CGO_ENABLED=0 to build a statically linked binary without C dependencies.
# -ldflags="-w -s" to strip debug information and reduce binary size.
ENV CGO_ENABLED=0
RUN go build -ldflags="-w -s" -o /auth-service ./cmd/http/main.go

# Stage 2: Final stage
# Use scratch for a minimal image.
FROM scratch AS final

# Set working directory
WORKDIR /app

# Copy the configuration file from the builder stage.
# Note: For production, it's often better to manage configuration via environment variables
# or mounted config files rather than baking it into the image.
COPY --from=builder /app/config/env.json ./config/env.json

# Copy the static executable
COPY --from=builder /auth-service /auth-service

# (Optional but recommended) Define a non-root user if not using scratch or if scratch had user support
# USER nonroot:nonroot

# Expose port (though this is more for documentation; actual port mapping is done during `docker run`)
# The actual port is read from env.json by the application. Assuming 8080 as a common default.
EXPOSE 8080

# Healthcheck (optional, adjust as needed)
# This is a basic healthcheck. A dedicated /health endpoint in the app would be better.
# For scratch, we can't use curl/wget. If the app exits on error, Docker can restart it.
# If a custom health check binary is built and included, that could be used.
# For now, relying on the app to exit on fatal errors. A simple CMD execution can act as a basic check.
# HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
#   CMD [ "/auth-service" ] # This isn't a real healthcheck, just an example if it were a health check script

# Command to run the executable
ENTRYPOINT ["/auth-service"]