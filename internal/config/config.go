package config

import (
    "time"

    "github.com/spf13/viper"
)

type Config struct {
    ServerPort  string
    ServerHost  string
    AppEnv      string

    DBHost     string
    DBPort     string
    DBUser     string
    DBPassword string
    DBName     string
    DBSSLMode  string

    JWTSecret     string
    JWTExpiration time.Duration

    SMTPHost     string
    SMTPPort     string
    SMTPUsername string
    SMTPPassword string
    SMTPFrom     string

    DefaultPageSize int
    MaxPageSize     int
}

func LoadConfig() (*Config, error) {
    viper.SetConfigFile(".env")
    viper.AutomaticEnv()

    if err := viper.ReadInConfig(); err != nil {
        return nil, err
    }

    jwtExp, _ := time.ParseDuration(viper.GetString("JWT_EXPIRATION"))

    config := &Config{
        ServerPort: viper.GetString("SERVER_PORT"),
        ServerHost: viper.GetString("SERVER_HOST"),
        AppEnv:     viper.GetString("APP_ENV"),

        DBHost:     viper.GetString("DB_HOST"),
        DBPort:     viper.GetString("DB_PORT"),
        DBUser:     viper.GetString("DB_USER"),
        DBPassword: viper.GetString("DB_PASSWORD"),
        DBName:     viper.GetString("DB_NAME"),
        DBSSLMode:  viper.GetString("DB_SSLMODE"),

        JWTSecret:     viper.GetString("JWT_SECRET"),
        JWTExpiration: jwtExp,

        SMTPHost:     viper.GetString("SMTP_HOST"),
        SMTPPort:     viper.GetString("SMTP_PORT"),
        SMTPUsername: viper.GetString("SMTP_USERNAME"),
        SMTPPassword: viper.GetString("SMTP_PASSWORD"),
        SMTPFrom:     viper.GetString("SMTP_FROM"),

        DefaultPageSize: viper.GetInt("DEFAULT_PAGE_SIZE"),
        MaxPageSize:     viper.GetInt("MAX_PAGE_SIZE"),
    }

    return config, nil
}