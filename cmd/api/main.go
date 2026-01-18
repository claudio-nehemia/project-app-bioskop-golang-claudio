package main

import (
    "context"
    "fmt"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "cinema-booking-api/internal/config"
    "cinema-booking-api/internal/database"
    "cinema-booking-api/internal/handler"
    "cinema-booking-api/internal/middleware"
    "cinema-booking-api/internal/repository"
    "cinema-booking-api/internal/service"

    "github.com/go-chi/chi/v5"
    chimiddleware "github.com/go-chi/chi/v5/middleware"
    "go.uber.org/zap"
)

func main() {
    // Load configuration
    cfg, err := config.LoadConfig()
    if err != nil {
        panic(fmt.Sprintf("Failed to load config: %v", err))
    }

    // Initialize logger
    logger, _ := zap.NewProduction()
    if cfg.AppEnv == "development" {
        logger, _ = zap.NewDevelopment()
    }
    defer logger.Sync()

    // Connect to database
    db, err := database.NewPostgresDB(cfg)
    if err != nil {
        logger.Fatal("Failed to connect to database", zap.Error(err))
    }
    defer db.Close()

    logger.Info("Database connected successfully")

    // Initialize repositories
    userRepo := repository.NewUserRepository(db)
    cinemaRepo := repository.NewCinemaRepository(db)
    bookingRepo := repository.NewBookingRepository(db)
    paymentRepo := repository.NewPaymentRepository(db)

    // Initialize services
    emailService := service.NewEmailService(cfg)
    authService := service.NewAuthService(userRepo, emailService, cfg, logger)
    cinemaService := service.NewCinemaService(cinemaRepo, logger)
    bookingService := service.NewBookingService(bookingRepo, cinemaRepo, logger)
    paymentService := service.NewPaymentService(paymentRepo, bookingRepo, logger)

    // Initialize handlers
    authHandler := handler.NewAuthHandler(authService, logger)
    cinemaHandler := handler.NewCinemaHandler(cinemaService, logger)
    bookingHandler := handler.NewBookingHandler(bookingService, logger)
    paymentHandler := handler.NewPaymentHandler(paymentService, logger)

    // Initialize router
    r := chi.NewRouter()

    // Global middleware
    r.Use(chimiddleware.RequestID)
    r.Use(chimiddleware.RealIP)
    r.Use(middleware.LoggerMiddleware(logger))
    r.Use(chimiddleware.Recoverer)
    r.Use(chimiddleware.Timeout(60 * time.Second))

    // Routes
    r.Route("/api", func(r chi.Router) {
        // Public routes
        r.Post("/register", authHandler.Register)
        r.Post("/login", authHandler.Login)
        r.Post("/verify-email", authHandler.VerifyEmail)
        r.Post("/resend-otp", authHandler.ResendOTP)

        // Cinema routes (public)
        r.Get("/cinemas", cinemaHandler.GetAllCinemas)
        r.Get("/cinemas/{cinemaId}", cinemaHandler.GetCinemaByID)
        r.Get("/cinemas/{cinemaId}/seats", cinemaHandler.GetSeatAvailability)

        // Payment methods (public)
        r.Get("/payment-methods", paymentHandler.GetPaymentMethods)

        // Protected routes
        r.Group(func(r chi.Router) {
            r.Use(middleware.AuthMiddleware(cfg.JWTSecret))

            // Logout
            r.Post("/logout", authHandler.Logout)

            // Booking routes
            r.Post("/booking", bookingHandler.CreateBooking)
            r.Get("/user/bookings", bookingHandler.GetUserBookings)

            // Payment
            r.Post("/pay", paymentHandler.ProcessPayment)
        })
    })

    // Health check
    r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
        w.Write([]byte("OK"))
    })

    // Start server
    server := &http.Server{
        Addr:         fmt.Sprintf("%s:%s", cfg.ServerHost, cfg.ServerPort),
        Handler:      r,
        ReadTimeout:  15 * time.Second,
        WriteTimeout: 15 * time.Second,
        IdleTimeout:  60 * time.Second,
    }

    // Graceful shutdown
    go func() {
        logger.Info("Server starting", zap.String("address", server.Addr))
        if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            logger.Fatal("Server failed to start", zap.Error(err))
        }
    }()

    // Wait for interrupt signal
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    logger.Info("Server shutting down...")

    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    if err := server.Shutdown(ctx); err != nil {
        logger.Fatal("Server forced to shutdown", zap.Error(err))
    }

    logger.Info("Server exited")
}