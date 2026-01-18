package service

import (
    "cinema-booking-api/internal/domain"
    "cinema-booking-api/internal/repository"
    "context"
    "errors"
    "fmt"
    "time"

    "github.com/google/uuid"
    "go.uber.org/zap"
)

type PaymentService interface {
    ProcessPayment(ctx context.Context, req *domain.PaymentRequest) (*domain.Payment, error)
    GetPaymentMethods(ctx context.Context) ([]*domain.PaymentMethod, error)
}

type paymentService struct {
    paymentRepo repository.PaymentRepository
    bookingRepo repository.BookingRepository
    logger      *zap.Logger
}

func NewPaymentService(
    paymentRepo repository.PaymentRepository,
    bookingRepo repository.BookingRepository,
    logger *zap.Logger,
) PaymentService {
    return &paymentService{
        paymentRepo: paymentRepo,
        bookingRepo: bookingRepo,
        logger:      logger,
    }
}

func (s *paymentService) ProcessPayment(ctx context.Context, req *domain.PaymentRequest) (*domain.Payment, error) {
    // Validate booking exists
    bookingID, err := uuid.Parse(req.BookingID)
    if err != nil {
        return nil, errors.New("invalid booking ID")
    }

    booking, err := s.bookingRepo.GetByID(ctx, bookingID)
    if err != nil {
        return nil, errors.New("booking not found")
    }

    if booking.Status == "confirmed" {
        return nil, errors.New("booking already paid")
    }

    // Check if payment already exists
    existingPayment, _ := s.paymentRepo.GetByBookingID(ctx, bookingID)
    if existingPayment != nil && existingPayment.Status == "success" {
        return nil, errors.New("payment already completed")
    }

    // Generate transaction ID
    transactionID := fmt.Sprintf("TRX-%d-%s", time.Now().Unix(), uuid.New().String()[:8])

    // Create payment
    payment := &domain.Payment{
        ID:            uuid.New(),
        BookingID:     bookingID,
        PaymentMethod: req.PaymentMethod,
        Amount:        booking.TotalPrice,
        Status:        "pending",
        TransactionID: transactionID,
    }

    if err := s.paymentRepo.Create(ctx, payment); err != nil {
        s.logger.Error("Failed to create payment", zap.Error(err))
        return nil, err
    }

    // Simulate payment processing asynchronously with goroutine
    go func() {
        time.Sleep(2 * time.Second) // Simulate payment gateway delay

        // Update payment status
        if err := s.paymentRepo.UpdateStatus(context.Background(), payment.ID, "success"); err != nil {
            s.logger.Error("Failed to update payment status", zap.Error(err))
            return
        }

        // Update booking status
        if err := s.bookingRepo.UpdateStatus(context.Background(), bookingID, "confirmed"); err != nil {
            s.logger.Error("Failed to update booking status", zap.Error(err))
            return
        }

        s.logger.Info("Payment processed successfully",
            zap.String("transaction_id", transactionID),
            zap.String("booking_id", bookingID.String()),
        )
    }()

    return payment, nil
}

func (s *paymentService) GetPaymentMethods(ctx context.Context) ([]*domain.PaymentMethod, error) {
    methods, err := s.paymentRepo.GetPaymentMethods(ctx)
    if err != nil {
        s.logger.Error("Failed to get payment methods", zap.Error(err))
        return nil, err
    }

    return methods, nil
}
