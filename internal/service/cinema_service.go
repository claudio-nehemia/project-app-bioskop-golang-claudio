package service

import (
    "cinema-booking-api/internal/domain"
    "cinema-booking-api/internal/repository"
    "context"
    "math"

    "github.com/google/uuid"
    "go.uber.org/zap"
)

type CinemaService interface {
    GetAllCinemas(ctx context.Context, page, pageSize int) (*domain.PaginatedResponse, error)
    GetCinemaByID(ctx context.Context, id string) (*domain.Cinema, error)
    GetSeatAvailability(ctx context.Context, cinemaID, date, time string) ([]*domain.Seat, error)
}

type cinemaService struct {
    repo   repository.CinemaRepository
    logger *zap.Logger
}

func NewCinemaService(repo repository.CinemaRepository, logger *zap.Logger) CinemaService {
    return &cinemaService{repo: repo, logger: logger}
}

func (s *cinemaService) GetAllCinemas(ctx context.Context, page, pageSize int) (*domain.PaginatedResponse, error) {
    if page < 1 {
        page = 1
    }
    if pageSize < 1 || pageSize > 100 {
        pageSize = 10
    }

    cinemas, total, err := s.repo.GetAll(ctx, page, pageSize)
    if err != nil {
        s.logger.Error("Failed to get cinemas", zap.Error(err))
        return nil, err
    }

    totalPages := int(math.Ceil(float64(total) / float64(pageSize)))

    return &domain.PaginatedResponse{
        Data:       cinemas,
        Page:       page,
        PageSize:   pageSize,
        TotalItems: total,
        TotalPages: totalPages,
    }, nil
}

func (s *cinemaService) GetCinemaByID(ctx context.Context, id string) (*domain.Cinema, error) {
    cinemaID, err := uuid.Parse(id)
    if err != nil {
        return nil, err
    }

    cinema, err := s.repo.GetByID(ctx, cinemaID)
    if err != nil {
        s.logger.Error("Failed to get cinema", zap.Error(err), zap.String("cinema_id", id))
        return nil, err
    }

    return cinema, nil
}

func (s *cinemaService) GetSeatAvailability(ctx context.Context, cinemaID, date, time string) ([]*domain.Seat, error) {
    id, err := uuid.Parse(cinemaID)
    if err != nil {
        return nil, err
    }

    seats, err := s.repo.GetSeats(ctx, id, date, time)
    if err != nil {
        s.logger.Error("Failed to get seat availability", zap.Error(err))
        return nil, err
    }

    return seats, nil
}
