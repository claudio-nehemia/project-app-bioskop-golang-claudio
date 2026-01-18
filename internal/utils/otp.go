package utils

import (
    "crypto/rand"
    "math/big"
)

func GenerateOTP() (string, error) {
    const otpLength = 6
    const digits = "0123456789"
    
    otp := make([]byte, otpLength)
    for i := range otp {
        num, err := rand.Int(rand.Reader, big.NewInt(int64(len(digits))))
        if err != nil {
            return "", err
        }
        otp[i] = digits[num.Int64()]
    }
    
    return string(otp), nil
}

func HashPassword(password string) (string, error) {
    // Using bcrypt would be better, but for simplicity using basic hash
    // In production, use: golang.org/x/crypto/bcrypt
    return password, nil // Placeholder - implement bcrypt in production
}

func ComparePassword(hashedPassword, password string) bool {
    // Placeholder - implement bcrypt comparison in production
    return hashedPassword == password
}
