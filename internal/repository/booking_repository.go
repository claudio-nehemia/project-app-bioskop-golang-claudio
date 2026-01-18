package repository

import (
    "cinema-booking-api/internal/domain"
    "context"
    "errors"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
)

type BookingRepository interface {
    Create(ctx context.Context, booking *domain.Booking) error
    GetByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.Booking, error)
    GetByID(ctx context.Context, id uuid.UUID) (*domain.Booking, error)
    UpdateStatus(ctx context.Context, id uuid.UUID, status string) error
    IsSeatBooked(ctx context.Context, seatID uuid.UUID, date, time string) (bool, error)
}

type bookingRepository struct {
    db *pgxpool.Pool
}

func NewBookingRepository(db *pgxpool.Pool) BookingRepository {
    return &bookingRepository{db: db}
}

func (r *bookingRepository) Create(ctx context.Context, booking *domain.Booking) error {
    query := `
        INSERT INTO bookings (id, user_id, cinema_id, seat_id, showtime_id, booking_date, booking_time, status, total_price)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
        RETURNING created_at, updated_at
    `

    err := r.db.QueryRow(ctx, query,
        booking.ID, booking.UserID, booking.CinemaID, booking.SeatID,
        booking.ShowtimeID, booking.BookingDate, booking.BookingTime,
        booking.Status, booking.TotalPrice,
    ).Scan(&booking.CreatedAt, &booking.UpdatedAt)

    return err
}

func (r *bookingRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.Booking, error) {
    query := `
        SELECT id, user_id, cinema_id, seat_id, showtime_id, booking_date, 
               booking_time, status, total_price, created_at, updated_at
        FROM bookings
        WHERE user_id = $1
        ORDER BY created_at DESC
    `

    rows, err := r.db.Query(ctx, query, userID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    bookings := []*domain.Booking{}
    for rows.Next() {
        booking := &domain.Booking{}
        err := rows.Scan(
            &booking.ID, &booking.UserID, &booking.CinemaID, &booking.SeatID,
            &booking.ShowtimeID, &booking.BookingDate, &booking.BookingTime,
            &booking.Status, &booking.TotalPrice, &booking.CreatedAt, &booking.UpdatedAt,
        )
        if err != nil {
            return nil, err
        }
        bookings = append(bookings, booking)
    }

    return bookings, nil
}

func (r *bookingRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Booking, error) {
    query := `
        SELECT id, user_id, cinema_id, seat_id, showtime_id, booking_date,
               booking_time, status, total_price, created_at, updated_at
        FROM bookings WHERE id = $1
    `

    booking := &domain.Booking{}
    err := r.db.QueryRow(ctx, query, id).Scan(
        &booking.ID, &booking.UserID, &booking.CinemaID, &booking.SeatID,
        &booking.ShowtimeID, &booking.BookingDate, &booking.BookingTime,
        &booking.Status, &booking.TotalPrice, &booking.CreatedAt, &booking.UpdatedAt,
    )

    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return nil, errors.New("booking not found")
        }
        return nil, err
    }

    return booking, nil
}

func (r *bookingRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
    query := `UPDATE bookings SET status = $1, updated_at = NOW() WHERE id = $2`
    _, err := r.db.Exec(ctx, query, status, id)
    return err
}

func (r *bookingRepository) IsSeatBooked(ctx context.Context, seatID uuid.UUID, date, time string) (bool, error) {
    query := `
        SELECT EXISTS(
            SELECT 1 FROM bookings 
            WHERE seat_id = $1 
            AND booking_date = $2 
            AND booking_time = $3
            AND status IN ('confirmed', 'pending')
        )
    `

    var exists bool
    err := r.db.QueryRow(ctx, query, seatID, date, time).Scan(&exists)
    return exists, err
}
