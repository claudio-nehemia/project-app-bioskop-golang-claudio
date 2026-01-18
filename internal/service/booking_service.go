package service

import (
    "cinema-booking-api/internal/domain"
    "cinema-booking-api/internal/repository"
    "context"
    "errors"

    "github.com/google/uuid"
    "go.uber.org/zap"
)

type BookingService interface {
    CreateBooking(ctx context.Context, userID uuid.UUID, req *domain.BookingRequest) (*domain.Booking, error)
    GetUserBookings(ctx context.Context, userID uuid.UUID) ([]*domain.Booking, error)
}

type bookingService struct {
    bookingRepo repository.BookingRepository
    cinemaRepo  repository.CinemaRepository
    logger      *zap.Logger
}

func NewBookingService(
    bookingRepo repository.BookingRepository,
    cinemaRepo repository.CinemaRepository,
    logger *zap.Logger,
) BookingService {
    return &bookingService{
        bookingRepo: bookingRepo,
        cinemaRepo:  cinemaRepo,
        logger:      logger,
    }
}

func (s *bookingService) CreateBooking(ctx context.Context, userID uuid.UUID, req *domain.BookingRequest) (*domain.Booking, error) {
    // Validate cinema exists
    cinemaID, err := uuid.Parse(req.CinemaID)
    if err != nil {
        return nil, errors.New("invalid cinema ID")
    }

    cinema, err := s.cinemaRepo.GetByID(ctx, cinemaID)
    if err != nil {
        return nil, errors.New("cinema not found")
    }

    // Validate seat exists and is available
    seatID, err := uuid.Parse(req.SeatID)
    if err != nil {
        return nil, errors.New("invalid seat ID")
    }

    isBooked, err := s.bookingRepo.IsSeatBooked(ctx, seatID, req.Date, req.Time)
    if err != nil {
        s.logger.Error("Failed to check seat availability", zap.Error(err))
        return nil, err
    }

    if isBooked {
        return nil, errors.New("seat already booked for this showtime")
    }

    // Create booking
    booking := &domain.Booking{
        ID:          uuid.New(),
        UserID:      userID,
        CinemaID:    cinemaID,
        SeatID:      seatID,
        ShowtimeID:  uuid.New(), // In real app, this should come from showtimes table
        BookingDate: req.Date,
        BookingTime: req.Time,
        Status:      "pending",
        TotalPrice:  50000.0, // Default price, should come from cinema/showtime pricing
    }

    if err := s.bookingRepo.Create(ctx, booking); err != nil {
        s.logger.Error("Failed to create booking", zap.Error(err))
        return nil, err
    }

    s.logger.Info("Booking created successfully",
        zap.String("booking_id", booking.ID.String()),
        zap.String("cinema", cinema.Name),
    )

    return booking, nil
}

func (s *bookingService) GetUserBookings(ctx context.Context, userID uuid.UUID) ([]*domain.Booking, error) {
    bookings, err := s.bookingRepo.GetByUserID(ctx, userID)
    if err != nil {
        s.logger.Error("Failed to get user bookings", zap.Error(err))
        return nil, err
    }

    return bookings, nil
}
