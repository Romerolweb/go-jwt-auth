# Authentication Microservice Documentation

## 1. Overview

This document provides details about the Authentication Microservice. Its primary purpose is to handle user registration and login, issuing JSON Web Tokens (JWTs) upon successful authentication. These tokens can then be used to access protected resources in other microservices within an e-commerce platform.

The service is built using Go, with the Fiber web framework and MongoDB for data persistence.

## 2. Project Structure

The project follows a clean architecture pattern, separating concerns into domain, application, and infrastructure layers.

-   `cmd/http/main.go`: Entry point for the HTTP server. Initializes dependencies and starts the service.
-   `config/`: Contains configuration files (`env.json`) and logic for loading them.
    -   `pkg/config/`: Application and infrastructure logic for configuration management.
-   `docs/`: Contains Swagger auto-generated API documentation.
-   `documentation/`: Contains manually written documentation like this file.
-   `internal/user/`: Core logic for user authentication.
    -   `application/`: Contains use cases (e.g., user creation, login).
    -   `domain/models/`: Defines core data structures (e.g., `User`, `AuthRequest`).
    -   `domain/ports/`: Defines interfaces for application services, handlers, and repositories.
    -   `infrastructure/handlers/`: HTTP handlers (using Fiber) for user-related endpoints.
    -   `infrastructure/repositories/`: Data persistence logic (MongoDB implementation for user data).
-   `pkg/`: Shared packages and utilities.
    -   `custom-errors/`: Defines custom error types used across the application.
    -   `factories/`: Factory for initializing and wiring dependencies.
    -   `logger/`: Logging setup and implementation.
    -   `middleware/`: HTTP middleware, including JWT authentication.
    -   `server/`: HTTP server setup (Fiber).
    -   `validator/`: Data validation logic.
-   `scripts/`: Utility scripts for building, testing, running, etc.
-   `go.mod`, `go.sum`: Go module dependency management.
-   `makefile`: Makefile for common development tasks.

## 3. API Endpoints

All API endpoints are prefixed with `/api/v1`.

### 3.1. User Registration

-   **Endpoint:** `POST /register`
-   **Description:** Registers a new user in the system.
-   **Request Body:** `application/json`
    ```json
    {
        "email": "user@example.com",
        "password": "Password123!",
        "password_confirmation": "Password123!"
    }
    ```
    -   `email` (string, required): User's email address. Must be unique.
    -   `password` (string, required): User's password.
    -   `password_confirmation` (string, required): Must match `password`.
-   **Success Response (200 OK):**
    ```json
    {
        "message": "User created successfully"
    }
    ```
-   **Error Responses:**
    -   `400 Bad Request`: Invalid request body, password mismatch, validation errors (e.g., invalid email format, password does not meet complexity requirements if any are enforced by `utils.IsValid`).
        ```json
        {
            "error": "password confirmation is not same as password"
        }
        ```
    -   `500 Internal Server Error`: Server-side issue (e.g., database error, error hashing password).
        ```json
        {
            "error": "An unexpected error occurred during registration."
        }
        ```
        or
        ```json
        {
            "error": "Failed to process registration due to an internal error."
        }
        ```


### 3.2. User Login

-   **Endpoint:** `POST /login`
-   **Description:** Authenticates a user and returns a JWT.
-   **Request Body:** `application/json`
    ```json
    {
        "email": "user@example.com",
        "password": "Password123!"
    }
    ```
    -   `email` (string, required): User's email address.
    -   `password` (string, required): User's password.
-   **Success Response (200 OK):**
    ```json
    {
        "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." // JWT string
    }
    ```
-   **Error Responses:**
    -   `400 Bad Request`: Invalid request body.
    -   `401 Unauthorized`: Invalid credentials (email or password incorrect).
        ```json
        {
            "error": "invalid credentials"
        }
        ```
    -   `500 Internal Server Error`: Server-side issue.
        ```json
        {
            "error": "An unexpected error occurred during login."
        }
        ```

### 3.3. Protected Endpoint (Example)

-   **Endpoint:** `GET /secret`
-   **Description:** An example endpoint protected by JWT authentication. Requires a valid JWT in the `Authorization` header.
-   **Headers:**
    -   `Authorization: Bearer <JWT_TOKEN>`
-   **Success Response (200 OK):**
    ```
    Welcome 👋user@example.com
    ```
-   **Error Responses:**
    -   `401 Unauthorized`: Missing, invalid, or expired JWT.

## 4. Setup and Running

### 4.1. Configuration

Configuration is managed via `config/env.json`. An example `config/env.example.json` is provided.
Key JWT settings:
-   `jwt.secret`: A strong, randomly generated secret key for signing JWTs. **This must be kept secure.**
-   `jwt.days_of_expiration`: Number of days until a JWT expires.

### 4.2. Dependencies
- Go (version specified in `go.mod`, e.g., 1.19 or higher)
- MongoDB instance running and accessible.

### 4.3. Running the Service
1.  Copy `config/env.example.json` to `config/env.json` and update with your environment details (MongoDB URI, JWT secret, etc.).
2.  Install dependencies: `go mod tidy`
3.  Run the service:
    -   Using Go: `go run cmd/http/main.go`
    -   Using Makefile: `make run` (or a similar target if defined)

## 5. Key Design Decisions

-   **Web Framework:** Fiber (`github.com/gofiber/fiber/v2`) for its performance and ease of use.
-   **Database:** MongoDB, accessed via `go.mongodb.org/mongo-driver`. Chosen for flexibility.
-   **Authentication:** JSON Web Tokens (JWT) using `github.com/golang-jwt/jwt/v4` for generation and `github.com/gofiber/jwt/v3` (jwtware) for middleware validation.
-   **Password Security:** Passwords are hashed using `bcrypt` (`golang.org/x/crypto/bcrypt`).
-   **Configuration:** Loaded from a JSON file, allowing easy changes for different environments.
-   **Logging:** Custom logger implemented (outputting to CSV in `logs/log.csv` by default).
-   **Validation:** Request data is validated using a custom validator service.

## 6. Security Considerations

-   **Password Hashing:** `bcrypt` is used for hashing passwords, which is a strong, adaptive hashing algorithm that includes salting automatically.
-   **JWT Security:**
    -   **Secret Key:** The JWT signing secret (`jwt.secret` in config) is critical. It **must** be a high-entropy, randomly generated string and kept confidential. In production, manage this via environment variables or a secure secrets management system. Do not commit the actual production secret to version control.
    -   **Algorithm:** HS256 (HMAC with SHA-256) is used. While secure if the secret is strong and kept confidential, consider RS256 (RSA) if tokens need to be verified by third-party services that should not have access to the signing secret.
    -   **Expiration:** JWTs have an expiration time (`exp` claim) set by `jwt.days_of_expiration` to limit their validity.
    -   **Transmission:** Always transmit JWTs over HTTPS to prevent interception.
    -   **Claims:** The JWT includes:
        -   `ID`: User's unique identifier.
        -   `email`: User's email.
        -   `created_at`: Timestamp of user creation.
        -   `exp`: Token expiration timestamp.
        -   `jti`: JWT ID, a unique identifier for the token itself, useful for potential future revocation mechanisms.
-   **Input Validation:** All incoming request data (bodies, parameters) should be rigorously validated to prevent common vulnerabilities like injection attacks. The service uses a validator for request DTOs.
-   **Error Handling:** Generic error messages are returned for server-side errors to avoid leaking sensitive internal information.
-   **HTTPS:** In a production environment, the service must be run behind a reverse proxy (like Nginx or Caddy) that handles TLS/SSL termination, ensuring all communication is over HTTPS.

## 7. Future Considerations / Potential Improvements

-   **Token Revocation:** Implement a mechanism for revoking JWTs (e.g., using a blacklist based on `jti`).
-   **Refresh Tokens:** Implement refresh tokens for a more robust session management strategy, allowing long-lived sessions without long-lived access tokens.
-   **Rate Limiting:** Add rate limiting to login and registration endpoints to protect against brute-force attacks.
-   **More Granular Roles/Permissions:** If the system evolves, integrate a more sophisticated role-based access control (RBAC) system.
-   **Password Complexity Rules:** The `utils.IsValid` function can be enhanced to enforce stronger password complexity rules (currently, the user model's validation for password format is commented out as it should apply to plaintext). These rules should be clearly communicated to the user.
-   **Database Indexing:** Ensure appropriate indexes are created in MongoDB (e.g., on the `email` field in the `users` collection for efficient lookups).
-   **Test Coverage:** Continue to improve unit and integration test coverage.
