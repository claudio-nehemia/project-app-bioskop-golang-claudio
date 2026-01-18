package service

import (
    "cinema-booking-api/internal/config"
    "fmt"
    "net/smtp"
)

type EmailService interface {
    SendOTP(email, otpCode string) error
    SendBookingConfirmation(email, bookingID string) error
}

type emailService struct {
    config *config.Config
}

func NewEmailService(cfg *config.Config) EmailService {
    return &emailService{config: cfg}
}

func (s *emailService) SendOTP(email, otpCode string) error {
    subject := "Email Verification - Cinema Booking"
    body := fmt.Sprintf(`
        Email Verification
        Your OTP code is: %s
        This code will expire in 10 minutes.
    `, otpCode)

    return s.sendEmail(email, subject, body)
}

func (s *emailService) SendBookingConfirmation(email, bookingID string) error {
    subject := "Booking Confirmation - Cinema Booking"
    body := fmt.Sprintf(`
        Booking Confirmed!
        Your booking ID: %s
        Thank you for using our service.
    `, bookingID)

    return s.sendEmail(email, subject, body)
}

func (s *emailService) sendEmail(to, subject, body string) error {
    // Setup authentication
    auth := smtp.PlainAuth("",
        s.config.SMTPUsername,
        s.config.SMTPPassword,
        s.config.SMTPHost,
    )

    // Compose message
    msg := []byte(fmt.Sprintf(
        "From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n%s",
        s.config.SMTPFrom, to, subject, body,
    ))

    // Send email
    addr := fmt.Sprintf("%s:%s", s.config.SMTPHost, s.config.SMTPPort)
    err := smtp.SendMail(addr, auth, s.config.SMTPFrom, []string{to}, msg)

    return err
}
