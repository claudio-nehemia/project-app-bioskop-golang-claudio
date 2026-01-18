package service

import (
    "cinema-booking-api/internal/config"
    "cinema-booking-api/internal/domain"
    "cinema-booking-api/internal/repository"
    "cinema-booking-api/internal/utils"
    "context"
    "errors"
    "time"

    "github.com/google/uuid"
    "go.uber.org/zap"
    "golang.org/x/crypto/bcrypt"
)

type AuthService interface {
    Register(ctx context.Context, req *domain.RegisterRequest) (*domain.User, error)
    Login(ctx context.Context, req *domain.LoginRequest) (string, *domain.User, error)
    Logout(ctx context.Context, token string) error
    VerifyEmail(ctx context.Context, req *domain.VerifyEmailRequest) error
    ResendOTP(ctx context.Context, email string) error
}

type authService struct {
    userRepo     repository.UserRepository
    emailService EmailService
    config       *config.Config
    logger       *zap.Logger
}

func NewAuthService(
    userRepo repository.UserRepository,
    emailService EmailService,
    config *config.Config,
    logger *zap.Logger,
) AuthService {
    return &authService{
        userRepo:     userRepo,
        emailService: emailService,
        config:       config,
        logger:       logger,
    }
}

func (s *authService) Register(ctx context.Context, req *domain.RegisterRequest) (*domain.User, error) {
    // Check if user exists
    existingUser, _ := s.userRepo.GetByEmail(ctx, req.Email)
    if existingUser != nil {
        return nil, errors.New("email already registered")
    }

    existingUser, _ = s.userRepo.GetByUsername(ctx, req.Username)
    if existingUser != nil {
        return nil, errors.New("username already taken")
    }

    // Hash password
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
    if err != nil {
        return nil, err
    }

    // Generate OTP
    otpCode, err := utils.GenerateOTP()
    if err != nil {
        return nil, err
    }

    otpExpiry := time.Now().Add(10 * time.Minute)

    // Create user
    user := &domain.User{
        ID:           uuid.New(),
        Username:     req.Username,
        Email:        req.Email,
        PasswordHash: string(hashedPassword),
        FullName:     req.FullName,
        Phone:        &req.Phone,
        IsVerified:   false,
        OTPCode:      &otpCode,
        OTPExpiry:    &otpExpiry,
    }

    if err := s.userRepo.Create(ctx, user); err != nil {
        s.logger.Error("Failed to create user", zap.Error(err))
        return nil, err
    }

    // Send OTP email asynchronously using goroutine
    go func() {
        if err := s.emailService.SendOTP(user.Email, otpCode); err != nil {
            s.logger.Error("Failed to send OTP email", zap.Error(err))
        }
    }()

    return user, nil
}

func (s *authService) Login(ctx context.Context, req *domain.LoginRequest) (string, *domain.User, error) {
    user, err := s.userRepo.GetByUsername(ctx, req.Username)
    if err != nil {
        return "", nil, errors.New("invalid credentials")
    }

    // Verify password
    if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
        return "", nil, errors.New("invalid credentials")
    }

    if !user.IsVerified {
        return "", nil, errors.New("email not verified, please verify your email first")
    }

    // Generate JWT token
    token, err := utils.GenerateJWT(user.ID, user.Username, user.Email, s.config.JWTSecret, s.config.JWTExpiration)
    if err != nil {
        return "", nil, err
    }

    // Save token to database
    tokenRecord := &domain.Token{
        ID:        uuid.New(),
        UserID:    user.ID,
        Token:     token,
        IsValid:   true,
        ExpiresAt: time.Now().Add(s.config.JWTExpiration),
    }

    if err := s.userRepo.SaveToken(ctx, tokenRecord); err != nil {
        s.logger.Error("Failed to save token", zap.Error(err))
    }

    return token, user, nil
}

func (s *authService) Logout(ctx context.Context, token string) error {
    return s.userRepo.InvalidateToken(ctx, token)
}

func (s *authService) VerifyEmail(ctx context.Context, req *domain.VerifyEmailRequest) error {
    user, err := s.userRepo.GetByEmail(ctx, req.Email)
    if err != nil {
        return errors.New("user not found")
    }

    if user.IsVerified {
        return errors.New("email already verified")
    }

    if user.OTPCode == nil || *user.OTPCode != req.OTPCode {
        return errors.New("invalid OTP code")
    }

    if user.OTPExpiry == nil || time.Now().After(*user.OTPExpiry) {
        return errors.New("OTP code expired")
    }

    return s.userRepo.VerifyEmail(ctx, req.Email)
}

func (s *authService) ResendOTP(ctx context.Context, email string) error {
    user, err := s.userRepo.GetByEmail(ctx, email)
    if err != nil {
        return errors.New("user not found")
    }

    if user.IsVerified {
        return errors.New("email already verified")
    }

    otpCode, err := utils.GenerateOTP()
    if err != nil {
        return err
    }

    otpExpiry := time.Now().Add(10 * time.Minute)

    if err := s.userRepo.UpdateOTP(ctx, email, otpCode, otpExpiry); err != nil {
        return err
    }

    // Send OTP email asynchronously
    go func() {
        if err := s.emailService.SendOTP(email, otpCode); err != nil {
            s.logger.Error("Failed to send OTP email", zap.Error(err))
        }
    }()

    return nil
}
