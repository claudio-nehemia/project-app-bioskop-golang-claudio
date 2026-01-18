package service_test

import (
    "cinema-booking-api/internal/config"
    "cinema-booking-api/internal/domain"
    "cinema-booking-api/internal/service"
    "context"
    "errors"
    "testing"
    "time"

    "github.com/google/uuid"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    "go.uber.org/zap"
)

// Mock repositories
type MockUserRepository struct {
    mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, user *domain.User) error {
    args := m.Called(ctx, user)
    return args.Error(0)
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
    args := m.Called(ctx, email)
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepository) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
    args := m.Called(ctx, username)
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
    args := m.Called(ctx, id)
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepository) UpdateOTP(ctx context.Context, email, otpCode string, expiry time.Time) error {
    args := m.Called(ctx, email, otpCode, expiry)
    return args.Error(0)
}

func (m *MockUserRepository) VerifyEmail(ctx context.Context, email string) error {
    args := m.Called(ctx, email)
    return args.Error(0)
}

func (m *MockUserRepository) SaveToken(ctx context.Context, token *domain.Token) error {
    args := m.Called(ctx, token)
    return args.Error(0)
}

func (m *MockUserRepository) InvalidateToken(ctx context.Context, tokenString string) error {
    args := m.Called(ctx, tokenString)
    return args.Error(0)
}

func (m *MockUserRepository) IsTokenValid(ctx context.Context, tokenString string) (bool, error) {
    args := m.Called(ctx, tokenString)
    return args.Bool(0), args.Error(1)
}

type MockEmailService struct {
    mock.Mock
}

func (m *MockEmailService) SendOTP(email, otpCode string) error {
    args := m.Called(email, otpCode)
    return args.Error(0)
}

func (m *MockEmailService) SendBookingConfirmation(email, bookingID string) error {
    args := m.Called(email, bookingID)
    return args.Error(0)
}

func TestAuthService_Register_Success(t *testing.T) {
    mockRepo := new(MockUserRepository)
    mockEmail := new(MockEmailService)
    logger, _ := zap.NewDevelopment()
    cfg := &config.Config{
        JWTSecret:     "test-secret",
        JWTExpiration: 24 * time.Hour,
    }

    authService := service.NewAuthService(mockRepo, mockEmail, cfg, logger)

    req := &domain.RegisterRequest{
        Username: "testuser",
        Email:    "test@example.com",
        Password: "password123",
        FullName: "Test User",
        Phone:    "08123456789",
    }

    mockRepo.On("GetByEmail", mock.Anything, req.Email).Return(nil, errors.New("not found"))
    mockRepo.On("GetByUsername", mock.Anything, req.Username).Return(nil, errors.New("not found"))
    mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.User")).Return(nil)
    mockEmail.On("SendOTP", req.Email, mock.AnythingOfType("string")).Return(nil)

    user, err := authService.Register(context.Background(), req)

    assert.NoError(t, err)
    assert.NotNil(t, user)
    assert.Equal(t, req.Email, user.Email)
    assert.Equal(t, req.Username, user.Username)
    mockRepo.AssertExpectations(t)
}

func TestAuthService_Register_EmailExists(t *testing.T) {
    mockRepo := new(MockUserRepository)
    mockEmail := new(MockEmailService)
    logger, _ := zap.NewDevelopment()
    cfg := &config.Config{}

    authService := service.NewAuthService(mockRepo, mockEmail, cfg, logger)

    req := &domain.RegisterRequest{
        Username: "testuser",
        Email:    "existing@example.com",
        Password: "password123",
        FullName: "Test User",
    }

    existingUser := &domain.User{
        ID:    uuid.New(),
        Email: req.Email,
    }

    mockRepo.On("GetByEmail", mock.Anything, req.Email).Return(existingUser, nil)

    user, err := authService.Register(context.Background(), req)

    assert.Error(t, err)
    assert.Nil(t, user)
    assert.Equal(t, "email already registered", err.Error())
}

func TestAuthService_VerifyEmail_Success(t *testing.T) {
    mockRepo := new(MockUserRepository)
    mockEmail := new(MockEmailService)
    logger, _ := zap.NewDevelopment()
    cfg := &config.Config{}

    authService := service.NewAuthService(mockRepo, mockEmail, cfg, logger)

    otpCode := "123456"
    otpExpiry := time.Now().Add(10 * time.Minute)

    user := &domain.User{
        ID:         uuid.New(),
        Email:      "test@example.com",
        IsVerified: false,
        OTPCode:    &otpCode,
        OTPExpiry:  &otpExpiry,
    }

    req := &domain.VerifyEmailRequest{
        Email:   user.Email,
        OTPCode: otpCode,
    }

    mockRepo.On("GetByEmail", mock.Anything, user.Email).Return(user, nil)
    mockRepo.On("VerifyEmail", mock.Anything, user.Email).Return(nil)

    err := authService.VerifyEmail(context.Background(), req)

    assert.NoError(t, err)
    mockRepo.AssertExpectations(t)
}
