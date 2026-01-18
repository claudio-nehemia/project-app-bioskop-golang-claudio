package repository

import (
    "cinema-booking-api/internal/domain"
    "context"
    "errors"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
)

type PaymentRepository interface {
    Create(ctx context.Context, payment *domain.Payment) error
    GetByID(ctx context.Context, id uuid.UUID) (*domain.Payment, error)
    GetByBookingID(ctx context.Context, bookingID uuid.UUID) (*domain.Payment, error)
    UpdateStatus(ctx context.Context, id uuid.UUID, status string) error
    GetPaymentMethods(ctx context.Context) ([]*domain.PaymentMethod, error)
}

type paymentRepository struct {
    db *pgxpool.Pool
}

func NewPaymentRepository(db *pgxpool.Pool) PaymentRepository {
    return &paymentRepository{db: db}
}

func (r *paymentRepository) Create(ctx context.Context, payment *domain.Payment) error {
    query := `
        INSERT INTO payments (id, booking_id, payment_method, amount, status, transaction_id)
        VALUES ($1, $2, $3, $4, $5, $6)
        RETURNING created_at
    `

    err := r.db.QueryRow(ctx, query,
        payment.ID, payment.BookingID, payment.PaymentMethod,
        payment.Amount, payment.Status, payment.TransactionID,
    ).Scan(&payment.CreatedAt)

    return err
}

func (r *paymentRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Payment, error) {
    query := `
        SELECT id, booking_id, payment_method, amount, status, transaction_id, paid_at, created_at
        FROM payments WHERE id = $1
    `

    payment := &domain.Payment{}
    err := r.db.QueryRow(ctx, query, id).Scan(
        &payment.ID, &payment.BookingID, &payment.PaymentMethod,
        &payment.Amount, &payment.Status, &payment.TransactionID,
        &payment.PaidAt, &payment.CreatedAt,
    )

    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return nil, errors.New("payment not found")
        }
        return nil, err
    }

    return payment, nil
}

func (r *paymentRepository) GetByBookingID(ctx context.Context, bookingID uuid.UUID) (*domain.Payment, error) {
    query := `
        SELECT id, booking_id, payment_method, amount, status, transaction_id, paid_at, created_at
        FROM payments WHERE booking_id = $1
    `

    payment := &domain.Payment{}
    err := r.db.QueryRow(ctx, query, bookingID).Scan(
        &payment.ID, &payment.BookingID, &payment.PaymentMethod,
        &payment.Amount, &payment.Status, &payment.TransactionID,
        &payment.PaidAt, &payment.CreatedAt,
    )

    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return nil, errors.New("payment not found")
        }
        return nil, err
    }

    return payment, nil
}

func (r *paymentRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
    query := `UPDATE payments SET status = $1, paid_at = NOW() WHERE id = $2`
    _, err := r.db.Exec(ctx, query, status, id)
    return err
}

func (r *paymentRepository) GetPaymentMethods(ctx context.Context) ([]*domain.PaymentMethod, error) {
    query := `
        SELECT id, name, code, is_active, created_at
        FROM payment_methods
        WHERE is_active = true
        ORDER BY name
    `

    rows, err := r.db.Query(ctx, query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    methods := []*domain.PaymentMethod{}
    for rows.Next() {
        method := &domain.PaymentMethod{}
        err := rows.Scan(&method.ID, &method.Name, &method.Code, &method.IsActive, &method.CreatedAt)
        if err != nil {
            return nil, err
        }
        methods = append(methods, method)
    }

    return methods, nil
}
