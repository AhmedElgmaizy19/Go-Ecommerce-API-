package config

import (
	"os"
	"strconv"
	"time"
	"github.com/joho/godotenv"
)


type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
	AWS      AWSConfig
	Upload   UploadConfig
}


type ServerConfig struct {
	Port string
	GinMode string
}


type DatabaseConfig struct {
	DB_HOST string
	DB_PORT string
	DB_USER string
	DB_PASSWORD string
	DB_NAME string
	SSL_MODE string
}


type JWTConfig struct {
	Secret string
	ExpiresIn time.Duration
	RefreshTokenExpires time.Duration
}


type AWSConfig struct {
	Region          string
	AccessKeyID     string
	SecretAccessKey string
	S3Bucket        string
	S3Endpoint      string
	EventQueueName  string
}


type UploadConfig struct {
	Path string
	MaxSize int64
}

func  Load() (*Config, error) {
	_ = godotenv.Load()
	
	jwtExpiresIn,err := time.ParseDuration(getEnv("JWT_EXPIRES_IN", "24h"))
	if err != nil {
		return nil, err
	}
	 
	RefreshTokenExpires,err := time.ParseDuration(getEnv("JWT_REFRESH_TOKEN_EXPIRES", "168h"))
	if err != nil {
		return nil, err
	}
	maxUploadSize, err := strconv.ParseInt(getEnv("MAX_UPLOAD_SIZE", "10485760"), 10, 64)
	if err != nil {
		return nil, err
	}

	return &Config{
		Server: ServerConfig{
			Port: getEnv("PORT", "8080"),
			GinMode: getEnv("GIN_MODE", "debug"),
		},
		Database: DatabaseConfig{
			DB_HOST: getEnv("DB_HOST", "localhost"),
			DB_PORT: getEnv("DB_PORT", "5432"),
			DB_USER: getEnv("DB_USER", "postgres"),
			DB_PASSWORD: getEnv("DB_PASSWORD", "password"),
			DB_NAME: getEnv("DB_NAME", "ecommerce_shop"),
			SSL_MODE: getEnv("SSL_MODE", "disable"),
		},
		JWT: JWTConfig{
			Secret: getEnv("JWT_SECRET", "your-secret-key"),
			ExpiresIn: jwtExpiresIn,
			RefreshTokenExpires: RefreshTokenExpires,
		},
		AWS: AWSConfig{
			Region: getEnv("AWS_REGION", "us-east-1"),
			AccessKeyID: getEnv("AWS_ACCESS_KEY_ID", ""),
			SecretAccessKey: getEnv("AWS_SECRET_ACCESS_KEY", ""),
			S3Bucket: getEnv("AWS_S3_BUCKET", ""),
			S3Endpoint: getEnv("AWS_S3_ENDPOINT", ""),
			EventQueueName: getEnv("AWS_EVENT_QUEUE_NAME", ""),
		},
		Upload: UploadConfig{
			Path: getEnv("UPLOAD_PATH", "./uploads"),
			MaxSize: maxUploadSize,
		},
	}, nil

}

func getEnv(key string , defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}