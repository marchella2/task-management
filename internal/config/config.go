package config

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                 string
	DBHost               string
	DBPort               string
	DBUser               string
	DBPassword           string
	DBName               string
	DBSSLMode            string
	JWTSecret            string
	ResetTokenExpiry     int
	CorsAllowOrigins     string
	CorsAllowHeaders     string
	CorsAllowMethods     string
	CorsAllowCredentials bool
}

func LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, relying on environment variables")
	}

	return &Config{
		Port:                 getEnv("PORT", "3000"),
		DBHost:               getEnv("DB_HOST", "localhost"),
		DBPort:               getEnv("DB_PORT", "5432"),
		DBUser:               getEnv("DB_USER", "postgres"),
		DBPassword:           getEnv("DB_PASSWORD", "postgres"),
		DBName:               getEnv("DB_NAME", "task_db"),
		DBSSLMode:            getEnv("DB_SSLMODE", "disable"),
		JWTSecret:            getEnv("JWT_SECRET", "supersecretkey"),
		ResetTokenExpiry:     getEnvAsInt("RESET_TOKEN_EXPIRY", 1),
		CorsAllowOrigins:     getEnv("CORS_ALLOW_ORIGINS", "http://localhost:3000"),
		CorsAllowHeaders:     getEnv("CORS_ALLOW_HEADERS", "Origin, Content-Type, Accept, Authorization"),
		CorsAllowMethods:     getEnv("CORS_ALLOW_METHODS", "GET, POST, PUT, DELETE, OPTIONS"),
		CorsAllowCredentials: getEnvAsBool("CORS_ALLOW_CREDENTIALS", true),
	}
}

func (c *Config) GetDSN() string {
	// Use key-value format
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName, c.DBSSLMode)
}

func getEnv(key, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultVal
}

func getEnvAsInt(key string, defaultVal int) int {
	valStr := getEnv(key, "")
	if valStr == "" {
		return defaultVal
	}
	val, err := strconv.Atoi(valStr)
	if err != nil {
		log.Printf("Warning: Invalid integer value for key %s: %s. Using default: %d", key, valStr, defaultVal)
		return defaultVal
	}
	return val
}

func getEnvAsBool(key string, defaultVal bool) bool {
	valStr := getEnv(key, "")
	if valStr == "" {
		return defaultVal
	}

	val, err := strconv.ParseBool(valStr)
	if err != nil {
		log.Printf("Warning: Invalid boolean value for key %s: %s. Using default: %t", key, valStr, defaultVal)
		return defaultVal
	}

	return val
}
