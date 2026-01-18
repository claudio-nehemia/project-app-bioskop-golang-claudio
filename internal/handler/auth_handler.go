package handler

import (
    "cinema-booking-api/internal/domain"
    "cinema-booking-api/internal/service"
    "cinema-booking-api/internal/utils"
    "encoding/json"
    "net/http"
    "strings"

    "go.uber.org/zap"
)

type AuthHandler struct {
    service service.AuthService
    logger  *zap.Logger
}

func NewAuthHandler(service service.AuthService, logger *zap.Logger) *AuthHandler {
    return &AuthHandler{service: service, logger: logger}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
    var req domain.RegisterRequest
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

    user, err := h.service.Register(r.Context(), &req)
    if err != nil {
        utils.ErrorResponse(w, http.StatusBadRequest, err.Error())
        return
    }

    utils.SuccessResponse(w, http.StatusCreated, "Registration successful. Please check your email for OTP verification.", map[string]interface{}{
        "user_id": user.ID,
        "email":   user.Email,
    })
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
    var req domain.LoginRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        utils.ErrorResponse(w, http.StatusBadRequest, "Invalid request body")
        return
    }

    if err := utils.ValidateStruct(&req); err != nil {
        utils.ErrorResponse(w, http.StatusBadRequest, "Validation failed")
        return
    }

    token, user, err := h.service.Login(r.Context(), &req)
    if err != nil {
        utils.ErrorResponse(w, http.StatusUnauthorized, err.Error())
        return
    }

    utils.SuccessResponse(w, http.StatusOK, "Login successful", map[string]interface{}{
        "token": token,
        "user": map[string]interface{}{
            "id":       user.ID,
            "username": user.Username,
            "email":    user.Email,
            "fullName": user.FullName,
        },
    })
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
    authHeader := r.Header.Get("Authorization")
    token := strings.TrimPrefix(authHeader, "Bearer ")

    if err := h.service.Logout(r.Context(), token); err != nil {
        utils.ErrorResponse(w, http.StatusInternalServerError, "Failed to logout")
        return
    }

    utils.SuccessResponse(w, http.StatusOK, "Logout successful", nil)
}

func (h *AuthHandler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
    var req domain.VerifyEmailRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        utils.ErrorResponse(w, http.StatusBadRequest, "Invalid request body")
        return
    }

    if err := utils.ValidateStruct(&req); err != nil {
        utils.ErrorResponse(w, http.StatusBadRequest, "Validation failed")
        return
    }

    if err := h.service.VerifyEmail(r.Context(), &req); err != nil {
        utils.ErrorResponse(w, http.StatusBadRequest, err.Error())
        return
    }

    utils.SuccessResponse(w, http.StatusOK, "Email verified successfully", nil)
}

func (h *AuthHandler) ResendOTP(w http.ResponseWriter, r *http.Request) {
    var req struct {
        Email string `json:"email" validate:"required,email"`
    }

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        utils.ErrorResponse(w, http.StatusBadRequest, "Invalid request body")
        return
    }

    if err := h.service.ResendOTP(r.Context(), req.Email); err != nil {
        utils.ErrorResponse(w, http.StatusBadRequest, err.Error())
        return
    }

    utils.SuccessResponse(w, http.StatusOK, "OTP sent successfully", nil)
}
