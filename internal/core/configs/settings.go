package configs

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Configs struct {
	DB     DatabaseConfig
	Server ServerConfig
	Logger LoggerConfig
}

type DatabaseConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	Database string
}

type ServerConfig struct {
	Port string
}

type LoggerConfig struct {
	Level string
}

func Init() *Configs {
	if err := godotenv.Load(); err != nil {
		log.Println("Using static env variables")
	}
	config := &Configs{}

	config.DB = DatabaseConfig{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     getEnv("DB_PORT", "5432"),
		Username: getEnv("DB_USER", "postgres"),
		Password: getEnv("DB_PASSWORD", "your-password"),
		Database: getEnv("DB_NAME", "your-db"),
	}

	config.Logger = LoggerConfig{
		Level: getEnv("LOG_LEVEL", "DEBUG"),
	}

	config.Server = ServerConfig{
		Port: getEnv("SERVER_PORT", "8080"),
	}

	return config
}

func (dbSettings DatabaseConfig) DBUrl() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		dbSettings.Username,
		dbSettings.Password,
		dbSettings.Host,
		dbSettings.Port,
		dbSettings.Database,
	)
}

func getEnv(key, defaultValue string) string {
	value, exists := os.LookupEnv(key)
	if !exists {
		return defaultValue
	}
	return value
}
