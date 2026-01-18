package handler

import (
    "cinema-booking-api/internal/domain"
    "cinema-booking-api/internal/middleware"
    "cinema-booking-api/internal/service"
    "cinema-booking-api/internal/utils"
    "encoding/json"
    "net/http"

    "go.uber.org/zap"
)

type BookingHandler struct {
    service service.BookingService
    logger  *zap.Logger
}

func NewBookingHandler(service service.BookingService, logger *zap.Logger) *BookingHandler {
    return &BookingHandler{service: service, logger: logger}
}

func (h *BookingHandler) CreateBooking(w http.ResponseWriter, r *http.Request) {
    claims, ok := middleware.GetUserFromContext(r.Context())
    if !ok {
        utils.ErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
        return
    }

    var req domain.BookingRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        utils.ErrorResponse(w, http.StatusBadRequest, "Invalid request body")
        return
    }

    if err := utils.ValidateStruct(&req); err != nil {
        errors := utils.GetValidationErrors(err)
        utils.WriteJSON(w, http.StatusBadRequest, map[string]interface{}{
            "success": false,
            "errors":  errors,
        })
        return
    }

    booking, err := h.service.CreateBooking(r.Context(), claims.UserID, &req)
    if err != nil {
        utils.ErrorResponse(w, http.StatusBadRequest, err.Error())
        return
    }

    utils.SuccessResponse(w, http.StatusCreated, "Booking created successfully", booking)
}

func (h *BookingHandler) GetUserBookings(w http.ResponseWriter, r *http.Request) {
    claims, ok := middleware.GetUserFromContext(r.Context())
    if !ok {
        utils.ErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
        return
    }

    bookings, err := h.service.GetUserBookings(r.Context(), claims.UserID)
    if err != nil {
        utils.ErrorResponse(w, http.StatusInternalServerError, "Failed to get bookings")
        return
    }

    utils.SuccessResponse(w, http.StatusOK, "Bookings retrieved successfully", bookings)
}
