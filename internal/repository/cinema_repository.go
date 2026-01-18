package repository

import (
    "cinema-booking-api/internal/domain"
    "context"
    "errors"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
)

type CinemaRepository interface {
    GetAll(ctx context.Context, page, pageSize int) ([]*domain.Cinema, int64, error)
    GetByID(ctx context.Context, id uuid.UUID) (*domain.Cinema, error)
    GetSeats(ctx context.Context, cinemaID uuid.UUID, date, time string) ([]*domain.Seat, error)
}

type cinemaRepository struct {
    db *pgxpool.Pool
}

func NewCinemaRepository(db *pgxpool.Pool) CinemaRepository {
    return &cinemaRepository{db: db}
}

func (r *cinemaRepository) GetAll(ctx context.Context, page, pageSize int) ([]*domain.Cinema, int64, error) {
    offset := (page - 1) * pageSize

    // Get total count
    var total int64
    countQuery := `SELECT COUNT(*) FROM cinemas`
    err := r.db.QueryRow(ctx, countQuery).Scan(&total)
    if err != nil {
        return nil, 0, err
    }

    // Get paginated data
    query := `
        SELECT id, name, location, city, total_seats, created_at, updated_at
        FROM cinemas
        ORDER BY created_at DESC
        LIMIT $1 OFFSET $2
    `

    rows, err := r.db.Query(ctx, query, pageSize, offset)
    if err != nil {
        return nil, 0, err
    }
    defer rows.Close()

    cinemas := []*domain.Cinema{}
    for rows.Next() {
        cinema := &domain.Cinema{}
        err := rows.Scan(
            &cinema.ID, &cinema.Name, &cinema.Location, &cinema.City,
            &cinema.TotalSeats, &cinema.CreatedAt, &cinema.UpdatedAt,
        )
        if err != nil {
            return nil, 0, err
        }
        cinemas = append(cinemas, cinema)
    }

    return cinemas, total, nil
}

func (r *cinemaRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Cinema, error) {
    query := `
        SELECT id, name, location, city, total_seats, created_at, updated_at
        FROM cinemas WHERE id = $1
    `

    cinema := &domain.Cinema{}
    err := r.db.QueryRow(ctx, query, id).Scan(
        &cinema.ID, &cinema.Name, &cinema.Location, &cinema.City,
        &cinema.TotalSeats, &cinema.CreatedAt, &cinema.UpdatedAt,
    )

    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return nil, errors.New("cinema not found")
        }
        return nil, err
    }

    return cinema, nil
}

func (r *cinemaRepository) GetSeats(ctx context.Context, cinemaID uuid.UUID, date, time string) ([]*domain.Seat, error) {
    query := `
        SELECT s.id, s.cinema_id, s.seat_number, s.row_name, s.seat_type, s.created_at,
               CASE WHEN b.id IS NOT NULL THEN true ELSE false END as is_booked
        FROM seats s
        LEFT JOIN bookings b ON s.id = b.seat_id 
            AND b.booking_date = $2 
            AND b.booking_time = $3
            AND b.status IN ('confirmed', 'pending')
        WHERE s.cinema_id = $1
        ORDER BY s.row_name, s.seat_number
    `

    rows, err := r.db.Query(ctx, query, cinemaID, date, time)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    seats := []*domain.Seat{}
    for rows.Next() {
        seat := &domain.Seat{}
        err := rows.Scan(
            &seat.ID, &seat.CinemaID, &seat.SeatNumber, &seat.RowName,
            &seat.SeatType, &seat.CreatedAt, &seat.IsBooked,
        )
        if err != nil {
            return nil, err
        }
        seats = append(seats, seat)
    }

    return seats, nil
}
