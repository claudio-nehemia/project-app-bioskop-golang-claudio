package domain

import (
    "time"

    "github.com/google/uuid"
)

// User represents a customer in the system
type User struct {
    ID           uuid.UUID  `json:"id"`
    Username     string     `json:"username"`
    Email        string     `json:"email"`
    PasswordHash string     `json:"-"`
    FullName     string     `json:"full_name"`
    Phone        *string    `json:"phone,omitempty"`
    IsVerified   bool       `json:"is_verified"`
    OTPCode      *string    `json:"-"`
    OTPExpiry    *time.Time `json:"-"`
    CreatedAt    time.Time  `json:"created_at"`
    UpdatedAt    time.Time  `json:"updated_at"`
}

// Cinema represents a cinema/theater
type Cinema struct {
    ID         uuid.UUID `json:"id"`
    Name       string    `json:"name"`
    Location   string    `json:"location"`
    City       string    `json:"city"`
    TotalSeats int       `json:"total_seats"`
    CreatedAt  time.Time `json:"created_at"`
    UpdatedAt  time.Time `json:"updated_at"`
}

// Seat represents a seat in a cinema
type Seat struct {
    ID         uuid.UUID `json:"id"`
    CinemaID   uuid.UUID `json:"cinema_id"`
    SeatNumber string    `json:"seat_number"`
    RowName    string    `json:"row_name"`
    SeatType   string    `json:"seat_type"`
    IsBooked   bool      `json:"is_booked"`
    CreatedAt  time.Time `json:"created_at"`
}

// Booking represents a ticket booking
type Booking struct {
    ID          uuid.UUID `json:"id"`
    UserID      uuid.UUID `json:"user_id"`
    CinemaID    uuid.UUID `json:"cinema_id"`
    SeatID      uuid.UUID `json:"seat_id"`
    ShowtimeID  uuid.UUID `json:"showtime_id"`
    BookingDate string    `json:"booking_date"`
    BookingTime string    `json:"booking_time"`
    Status      string    `json:"status"`
    TotalPrice  float64   `json:"total_price"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}

// Payment represents a payment transaction
type Payment struct {
    ID            uuid.UUID  `json:"id"`
    BookingID     uuid.UUID  `json:"booking_id"`
    PaymentMethod string     `json:"payment_method"`
    Amount        float64    `json:"amount"`
    Status        string     `json:"status"`
    TransactionID string     `json:"transaction_id"`
    PaidAt        *time.Time `json:"paid_at,omitempty"`
    CreatedAt     time.Time  `json:"created_at"`
}

// PaymentMethod represents available payment methods
type PaymentMethod struct {
    ID        uuid.UUID `json:"id"`
    Name      string    `json:"name"`
    Code      string    `json:"code"`
    IsActive  bool      `json:"is_active"`
    CreatedAt time.Time `json:"created_at"`
}

// Token represents JWT token for session management
type Token struct {
    ID        uuid.UUID `json:"id"`
    UserID    uuid.UUID `json:"user_id"`
    Token     string    `json:"token"`
    IsValid   bool      `json:"is_valid"`
    ExpiresAt time.Time `json:"expires_at"`
    CreatedAt time.Time `json:"created_at"`
}

// DTOs (Data Transfer Objects)

type RegisterRequest struct {
    Username string `json:"username" validate:"required,min=3,max=50"`
    Email    string `json:"email" validate:"required,email"`
    Password string `json:"password" validate:"required,min=6"`
    FullName string `json:"full_name" validate:"required,min=3"`
    Phone    string `json:"phone,omitempty"`
}

type LoginRequest struct {
    Username string `json:"username" validate:"required"`
    Password string `json:"password" validate:"required"`
}

type VerifyEmailRequest struct {
    Email   string `json:"email" validate:"required,email"`
    OTPCode string `json:"otp_code" validate:"required,len=6"`
}

type BookingRequest struct {
    CinemaID      string `json:"cinema_id" validate:"required,uuid"`
    SeatID        string `json:"seat_id" validate:"required,uuid"`
    Date          string `json:"date" validate:"required"`
    Time          string `json:"time" validate:"required"`
    PaymentMethod string `json:"payment_method" validate:"required"`
}

type PaymentRequest struct {
    BookingID      string                 `json:"booking_id" validate:"required,uuid"`
    PaymentMethod  string                 `json:"payment_method" validate:"required"`
    PaymentDetails map[string]interface{} `json:"payment_details,omitempty"`
}

type PaginationParams struct {
    Page     int `json:"page"`
    PageSize int `json:"page_size"`
}

type PaginatedResponse struct {
    Data       interface{} `json:"data"`
    Page       int         `json:"page"`
    PageSize   int         `json:"page_size"`
    TotalItems int64       `json:"total_items"`
    TotalPages int         `json:"total_pages"`
}
