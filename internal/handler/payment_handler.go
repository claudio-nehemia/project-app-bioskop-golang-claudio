package handler

import (
    "cinema-booking-api/internal/domain"
    "cinema-booking-api/internal/service"
    "cinema-booking-api/internal/utils"
    "encoding/json"
    "net/http"

    "go.uber.org/zap"
)

type PaymentHandler struct {
    service service.PaymentService
    logger  *zap.Logger
}

func NewPaymentHandler(service service.PaymentService, logger *zap.Logger) *PaymentHandler {
    return &PaymentHandler{service: service, logger: logger}
}

func (h *PaymentHandler) GetPaymentMethods(w http.ResponseWriter, r *http.Request) {
    methods, err := h.service.GetPaymentMethods(r.Context())
    if err != nil {
        utils.ErrorResponse(w, http.StatusInternalServerError, "Failed to get payment methods")
        return
    }

    utils.SuccessResponse(w, http.StatusOK, "Payment methods retrieved successfully", methods)
}

func (h *PaymentHandler) ProcessPayment(w http.ResponseWriter, r *http.Request) {
    var req domain.PaymentRequest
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

    payment, err := h.service.ProcessPayment(r.Context(), &req)
    if err != nil {
        utils.ErrorResponse(w, http.StatusBadRequest, err.Error())
        return
    }

    utils.SuccessResponse(w, http.StatusCreated, "Payment processing initiated", payment)
}
