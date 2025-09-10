# User API

A RESTful API for user management built with Go (Echo), MongoDB, and JWT Authentication, following Clean Architecture principles.

---

## 🚀 Project Setup & Run Instructions

### 1. Clone the repository


```sh
git clone https://github.com/PanudetNamna/7hunter-test.git
cd 7hunter-test
```

### 2. Configuration
Edit
    config/config.yaml
for non-secret settings (port, DB URI, etc.)
    config/secret.env
for secrets (JWT secret, DB password, etc.)

### 3. Run with Docker Compose 
    docker-compose up --build
API available at: http://localhost:8080
MongoDB available at: localhost:27017 , database : userdb


### JWT Token Usage Guide
Register: 
    POST /register
with name, email, password in request body

Login:
    POST /login
    with email, password in request body
    Response: { "token": "JWT_TOKEN_HERE" }

Use JWT:   
    Set header: Authorization: Bearer JWT_TOKEN_HERE
    for all /users endpoints.

### Sample API Requests & Responses
Register
    Request: POST /register
    {
        "name": "Alice",
        "email": "alice@example.com",
        "password": "password123"
    }
    Response:
        {
            "id": "uuid-string",
            "name": "Alice",
            "email": "alice@example.com",
            "created_at": "2024-06-09T12:00:00Z"
        }

Login
    Request: POST /login
    {
        "email": "alice@example.com",
        "password": "password123"
    }
    Response:
        {
            "token": "eyJhbGciOiJIUzI1NiIsInR..."
        }

List Users
    Request: GET /users
    Header: Authorization: Bearer <token>
    Response:
        [
            {
                "id": "uuid-string",
                "name": "Alice",
                "email": "alice@example.com",
                "created_at": "2024-06-09T12:00:00Z"
            }
        ]

Get User by ID
    Request: GET /users/{id}
  
    Header: Authorization: Bearer <token>
    Response:
        {
            "id": "uuid-string",
            "name": "Alice",
            "email": "alice@example.com",
            "created_at": "2024-06-09T12:00:00Z"
        }

Update User
    Request: PUT /users/{id}
        {
        "name": "New Name",
        "email": "newemail@example.com"
        }
    Header: Authorization: Bearer <token>
    Response:
        success

Delete User
    Request: DELETE /users/{id}
    Header: Authorization: Bearer <token>
    Response:
        success

### Error Response Example
    {
        "error": "validation failed: Email is required"
    }

### Assumptions & Decisions
-Clean Architecture: Domain, application, and infrastructure layers for maintainability.
-MongoDB: Official Go driver.
-JWT: HS256, secret loaded from config/env.
-Password Hashing: bcrypt.
-Input Validation: Uses go-playground/validator.
-Consistent Error Handling: All errors include a trace ID.
-Logging: zap logger, logs trace ID for each request.
-Unit Testing: Uses mocks for repository, no real DB required for unit tests.
-Dockerized: Docker Compose for API + MongoDB.
**No email verification or password reset flows in this version.
**No frontend UI (API only).

### Testing
    go test ./...
