# Go Fiber REST API - Clean Architecture

A clean, production-ready RESTful API boilerplate built with **Go (Golang)**, **Fiber v2**, **GORM**, **PostgreSQL**, **JWT Authentication (bcrypt)**, and **Docker**.

---

## 🛠 Tech Stack

- **Framework**: [Fiber v2](https://gofiber.io/)
- **ORM**: [GORM](https://gorm.io/)
- **Database**: PostgreSQL
- **Authentication**: JWT (`golang-jwt/jwt/v5`) & Password Hashing (`bcrypt`)
- **Validation**: [go-playground/validator/v10](https://github.com/go-playground/validator)
- **Containerization**: Docker & Docker Compose

---

## 🚀 Getting Started & Installation

### 1. Clone Repository
```bash
git clone https://github.com/your-username/go-fiber-api.git
cd go-fiber-api
```

### 2. Environment Configuration
Copy `.env.example` to `.env` and adjust your environment variables:
```bash
cp .env.example .env
```

`.env` configuration example:
```env
APP_ENV=development
APP_PORT=3000

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=your_database_name
DB_SSLMODE=disable

JWT_SECRET=your_secret_key
JWT_EXPIRATION_HOURS=24
```

### 3. Run Application

#### Option A: Run Locally
```bash
# Download dependencies
go mod tidy

# Run server
go run cmd/server/main.go
```

#### Option B: Run with Docker
```bash
docker compose up -d
```

---

