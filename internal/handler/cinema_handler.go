package handler

import (
    "cinema-booking-api/internal/service"
    "cinema-booking-api/internal/utils"
    "net/http"
    "strconv"

    "github.com/go-chi/chi/v5"
    "go.uber.org/zap"
)

type CinemaHandler struct {
    service service.CinemaService
    logger  *zap.Logger
}

func NewCinemaHandler(service service.CinemaService, logger *zap.Logger) *CinemaHandler {
    return &CinemaHandler{service: service, logger: logger}
}

func (h *CinemaHandler) GetAllCinemas(w http.ResponseWriter, r *http.Request) {
    page, _ := strconv.Atoi(r.URL.Query().Get("page"))
    pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))

    if page < 1 {
        page = 1
    }
    if pageSize < 1 {
        pageSize = 10
    }

    result, err := h.service.GetAllCinemas(r.Context(), page, pageSize)
    if err != nil {
        utils.ErrorResponse(w, http.StatusInternalServerError, "Failed to get cinemas")
        return
    }

    utils.SuccessResponse(w, http.StatusOK, "Cinemas retrieved successfully", result)
}

func (h *CinemaHandler) GetCinemaByID(w http.ResponseWriter, r *http.Request) {
    cinemaID := chi.URLParam(r, "cinemaId")

    cinema, err := h.service.GetCinemaByID(r.Context(), cinemaID)
    if err != nil {
        utils.ErrorResponse(w, http.StatusNotFound, "Cinema not found")
        return
    }

    utils.SuccessResponse(w, http.StatusOK, "Cinema retrieved successfully", cinema)
}

func (h *CinemaHandler) GetSeatAvailability(w http.ResponseWriter, r *http.Request) {
    cinemaID := chi.URLParam(r, "cinemaId")
    date := r.URL.Query().Get("date")
    time := r.URL.Query().Get("time")

    if date == "" || time == "" {
        utils.ErrorResponse(w, http.StatusBadRequest, "Date and time are required")
        return
    }

    seats, err := h.service.GetSeatAvailability(r.Context(), cinemaID, date, time)
    if err != nil {
        utils.ErrorResponse(w, http.StatusInternalServerError, "Failed to get seat availability")
        return
    }

    utils.SuccessResponse(w, http.StatusOK, "Seat availability retrieved successfully", seats)
}
