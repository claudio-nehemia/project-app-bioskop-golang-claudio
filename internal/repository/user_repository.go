package repository

import (
    "cinema-booking-api/internal/domain"
    "context"
    "errors"
    "time"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository interface {
    Create(ctx context.Context, user *domain.User) error
    GetByEmail(ctx context.Context, email string) (*domain.User, error)
    GetByUsername(ctx context.Context, username string) (*domain.User, error)
    GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
    UpdateOTP(ctx context.Context, email, otpCode string, expiry time.Time) error
    VerifyEmail(ctx context.Context, email string) error
    SaveToken(ctx context.Context, token *domain.Token) error
    InvalidateToken(ctx context.Context, tokenString string) error
    IsTokenValid(ctx context.Context, tokenString string) (bool, error)
}

type userRepository struct {
    db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) UserRepository {
    return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user *domain.User) error {
    query := `
        INSERT INTO users (id, username, email, password_hash, full_name, phone, otp_code, otp_expiry)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
        RETURNING created_at, updated_at
    `

    err := r.db.QueryRow(ctx, query,
        user.ID, user.Username, user.Email, user.PasswordHash,
        user.FullName, user.Phone, user.OTPCode, user.OTPExpiry,
    ).Scan(&user.CreatedAt, &user.UpdatedAt)

    return err
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
    query := `
        SELECT id, username, email, password_hash, full_name, phone, is_verified, 
               otp_code, otp_expiry, created_at, updated_at
        FROM users WHERE email = $1
    `

    user := &domain.User{}
    err := r.db.QueryRow(ctx, query, email).Scan(
        &user.ID, &user.Username, &user.Email, &user.PasswordHash,
        &user.FullName, &user.Phone, &user.IsVerified,
        &user.OTPCode, &user.OTPExpiry, &user.CreatedAt, &user.UpdatedAt,
    )

    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return nil, errors.New("user not found")
        }
        return nil, err
    }

    return user, nil
}

func (r *userRepository) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
    query := `
        SELECT id, username, email, password_hash, full_name, phone, is_verified,
               created_at, updated_at
        FROM users WHERE username = $1
    `

    user := &domain.User{}
    err := r.db.QueryRow(ctx, query, username).Scan(
        &user.ID, &user.Username, &user.Email, &user.PasswordHash,
        &user.FullName, &user.Phone, &user.IsVerified,
        &user.CreatedAt, &user.UpdatedAt,
    )

    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return nil, errors.New("user not found")
        }
        return nil, err
    }

    return user, nil
}

func (r *userRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
    query := `
        SELECT id, username, email, full_name, phone, is_verified, created_at, updated_at
        FROM users WHERE id = $1
    `

    user := &domain.User{}
    err := r.db.QueryRow(ctx, query, id).Scan(
        &user.ID, &user.Username, &user.Email, &user.FullName,
        &user.Phone, &user.IsVerified, &user.CreatedAt, &user.UpdatedAt,
    )

    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return nil, errors.New("user not found")
        }
        return nil, err
    }

    return user, nil
}

func (r *userRepository) UpdateOTP(ctx context.Context, email, otpCode string, expiry time.Time) error {
    query := `UPDATE users SET otp_code = $1, otp_expiry = $2 WHERE email = $3`
    _, err := r.db.Exec(ctx, query, otpCode, expiry, email)
    return err
}

func (r *userRepository) VerifyEmail(ctx context.Context, email string) error {
    query := `UPDATE users SET is_verified = true, otp_code = NULL, otp_expiry = NULL WHERE email = $1`
    _, err := r.db.Exec(ctx, query, email)
    return err
}

func (r *userRepository) SaveToken(ctx context.Context, token *domain.Token) error {
    query := `
        INSERT INTO tokens (id, user_id, token, is_valid, expires_at)
        VALUES ($1, $2, $3, $4, $5)
    `
    _, err := r.db.Exec(ctx, query, token.ID, token.UserID, token.Token, token.IsValid, token.ExpiresAt)
    return err
}

func (r *userRepository) InvalidateToken(ctx context.Context, tokenString string) error {
    query := `UPDATE tokens SET is_valid = false WHERE token = $1`
    _, err := r.db.Exec(ctx, query, tokenString)
    return err
}

func (r *userRepository) IsTokenValid(ctx context.Context, tokenString string) (bool, error) {
    query := `SELECT is_valid FROM tokens WHERE token = $1 AND expires_at > NOW()`
    var isValid bool
    err := r.db.QueryRow(ctx, query, tokenString).Scan(&isValid)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return false, nil
        }
        return false, err
    }
    return isValid, nil
}
