# Cinema Booking System - RESTful API

Aplikasi Cinema Booking System berbasis RESTful API menggunakan Golang, dengan fitur lengkap untuk registrasi user, pemilihan bioskop, booking kursi, dan pembayaran tiket.

## 🚀 Features

- ✅ User Registration & Authentication (JWT)
- ✅ Email OTP Verification
- ✅ Cinema & Seat Management
- ✅ Booking System
- ✅ Payment Processing
- ✅ Pagination
- ✅ Logging (Zap Logger)
- ✅ Input Validation
- ✅ Clean Architecture (Repository Pattern)
- ✅ Unit Tests
- ✅ Goroutines for async operations

## 🛠️ Tech Stack

- **Language**: Go 1.21+
- **Web Framework**: Chi Router
- **Database**: PostgreSQL (pgx/v5)
- **Config Management**: Viper
- **Logging**: Zap Logger
- **Validation**: go-playground/validator
- **Authentication**: JWT (golang-jwt)
- **Testing**: Testify, Mockery

## 📁 Project Structure

```
project-app-bioskop-golang-[nama]/
├── cmd/api/              # Application entry point
├── internal/
│   ├── config/          # Configuration management
│   ├── database/        # Database connection & migrations
│   ├── domain/          # Domain models & DTOs
│   ├── handler/         # HTTP handlers
│   ├── service/         # Business logic
│   ├── repository/      # Data access layer
│   ├── middleware/      # HTTP middleware
│   └── utils/           # Utility functions
├── tests/               # Unit tests
├── postman/             # Postman collection
├── .env                 # Environment variables
├── Makefile             # Build automation
└── README.md
```

## 🔧 Installation

### Prerequisites

- Go 1.21 or higher
- PostgreSQL 14+
- Make (optional)

### Setup

1. **Clone repository**
```bash
git clone https://github.com/[username]/project-app-bioskop-golang-[nama].git
cd project-app-bioskop-golang-[nama]
```

2. **Install dependencies**
```bash
go mod download
```

3. **Setup environment variables**
```bash
cp .env.example .env
# Edit .env with your configuration
```

4. **Create database**
```bash
createdb cinema_booking_db
```

5. **Run migrations**
```bash
make migrate-up
# Or manually:
psql -U postgres -d cinema_booking_db -f internal/database/migrations/schema.sql
```

6. **Run application**
```bash
make run
# Or:
go run cmd/api/main.go
```

Server will start on `http://localhost:8080`

## 📚 API Documentation

### Authentication Endpoints

#### 1. Register User
```http
POST /api/register
Content-Type: application/json

{
  "username": "johndoe",
  "email": "john@example.com",
  "password": "password123",
  "full_name": "John Doe",
  "phone": "08123456789"
}
```

#### 2. Verify Email
```http
POST /api/verify-email
Content-Type: application/json

{
  "email": "john@example.com",
  "otp_code": "123456"
}
```

#### 3. Login
```http
POST /api/login
Content-Type: application/json

{
  "username": "johndoe",
  "password": "password123"
}
```

#### 4. Logout
```http
POST /api/logout
Authorization: Bearer 
```

### Cinema Endpoints

#### 5. Get All Cinemas (with Pagination)
```http
GET /api/cinemas?page=1&page_size=10
```

#### 6. Get Cinema by ID
```http
GET /api/cinemas/{cinemaId}
```

#### 7. Get Seat Availability
```http
GET /api/cinemas/{cinemaId}/seats?date=2024-12-25&time=19:00
```

### Booking Endpoints (Requires Authentication)

#### 8. Create Booking
```http
POST /api/booking
Authorization: Bearer 
Content-Type: application/json

{
  "cinema_id": "uuid",
  "seat_id": "uuid",
  "date": "2024-12-25",
  "time": "19:00",
  "payment_method": "CREDIT_CARD"
}
```

#### 9. Get User Bookings
```http
GET /api/user/bookings
Authorization: Bearer 
```

### Payment Endpoints

#### 10. Get Payment Methods
```http
GET /api/payment-methods
```

#### 11. Process Payment (Requires Authentication)
```http
POST /api/pay
Authorization: Bearer 
Content-Type: application/json

{
  "booking_id": "uuid",
  "payment_method": "CREDIT_CARD",
  "payment_details": {
    "card_number": "1234567890123456",
    "cvv": "123"
  }
}
```

## 🧪 Testing

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# View coverage report
open coverage.html
```

## 📊 Database Schema

Lihat file `internal/database/migrations/schema.sql` untuk detail schema database.

Main tables:
- `users` - User accounts
- `cinemas` - Cinema/theater information
- `seats` - Seat information
- `bookings` - Ticket bookings
- `payments` - Payment transactions
- `payment_methods` - Available payment methods
- `tokens` - JWT token management

## 🎯 Features Implemented

### Required Features ✅
- [x] Routing with Chi Router
- [x] Input Validation
- [x] Pagination
- [x] Environment Variables (Viper)
- [x] Logging (Zap)
- [x] Repository Pattern
- [x] PostgreSQL with pgx/v5
- [x] JSON Input/Output
- [x] Proper HTTP Status Codes
- [x] JWT Authentication
- [x] Protected Endpoints

### Bonus Features ✅
- [x] Email OTP Verification
- [x] Unit Tests (>50% coverage)
- [x] DRY Principle
- [x] Goroutines for async operations

## 📝 Notes

- OTP dikirim via email saat registrasi (valid 10 menit)
- Token JWT valid selama 24 jam
- Payment processing berjalan async menggunakan goroutine
- Semua error di-log menggunakan Zap Logger
