package config

import (
	"context"
	"fmt"
	"time"

	"github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"
)

// RedisConfig holds Redis connection configuration
type RedisConfig struct {
	Host            string
	Port            int
	Password        string
	DB              int
	MaxRetries      int
	PoolSize        int
	MinIdleConns    int
	ConnMaxIdleTime time.Duration
	DialTimeout     time.Duration
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
}

// RabbitMQConfig holds RabbitMQ connection configuration
type RabbitMQConfig struct {
	Host              string
	Port              int
	User              string
	Password          string
	VHost             string
	ConnectionName    string
	Heartbeat         time.Duration
	ConnectionTimeout time.Duration
}

// NewRedis creates a new Redis client with the provided configuration
func NewRedis(ctx context.Context, config RedisConfig) (*redis.Client, error) {
	// Build Redis address
	addr := fmt.Sprintf("%s:%d", config.Host, config.Port)

	// Create Redis client with options
	client := redis.NewClient(&redis.Options{
		Addr:            addr,
		Password:        config.Password,
		DB:              config.DB,
		MaxRetries:      config.MaxRetries,
		PoolSize:        config.PoolSize,
		MinIdleConns:    config.MinIdleConns,
		ConnMaxIdleTime: config.ConnMaxIdleTime,
		DialTimeout:     config.DialTimeout,
		ReadTimeout:     config.ReadTimeout,
		WriteTimeout:    config.WriteTimeout,
	})

	// Verify connection with a ping
	if err := client.Ping(ctx).Err(); err != nil {
		client.Close()
		return nil, fmt.Errorf("failed to ping Redis: %w", err)
	}

	return client, nil
}

// NewRabbitMQ creates a new RabbitMQ connection with the provided configuration
func NewRabbitMQ(config RabbitMQConfig) (*amqp091.Connection, error) {
	// Build connection URL
	// Format: amqp://user:password@host:port/vhost
	url := fmt.Sprintf(
		"amqp://%s:%s@%s:%d/%s",
		config.User,
		config.Password,
		config.Host,
		config.Port,
		config.VHost,
	)

	// Configure connection properties
	amqpConfig := amqp091.Config{
		Heartbeat: config.Heartbeat,
		Locale:    "en_US",
		Properties: amqp091.Table{
			"connection_name": config.ConnectionName,
		},
	}

	// Create connection with timeout
	conn, err := amqp091.DialConfig(url, amqpConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	return conn, nil
}

// GetRedisConfigFromEnv creates RedisConfig from environment helper functions
func GetRedisConfigFromEnv(getEnv func(string, string) string, getEnvAsInt func(string, int) int) RedisConfig {
	return RedisConfig{
		Host:            getEnv("REDIS_HOST", "localhost"),
		Port:            getEnvAsInt("REDIS_PORT", 6379),
		Password:        getEnv("REDIS_PASSWORD", ""),
		DB:              getEnvAsInt("REDIS_DB", 0),
		MaxRetries:      getEnvAsInt("REDIS_MAX_RETRIES", 3),
		PoolSize:        getEnvAsInt("REDIS_POOL_SIZE", 10),
		MinIdleConns:    getEnvAsInt("REDIS_MIN_IDLE_CONNS", 5),
		ConnMaxIdleTime: time.Duration(getEnvAsInt("REDIS_CONN_MAX_IDLE_TIME", 300)) * time.Second,
		DialTimeout:     time.Duration(getEnvAsInt("REDIS_DIAL_TIMEOUT", 5)) * time.Second,
		ReadTimeout:     time.Duration(getEnvAsInt("REDIS_READ_TIMEOUT", 3)) * time.Second,
		WriteTimeout:    time.Duration(getEnvAsInt("REDIS_WRITE_TIMEOUT", 3)) * time.Second,
	}
}

// GetRabbitMQConfigFromEnv creates RabbitMQConfig from environment helper functions
func GetRabbitMQConfigFromEnv(getEnv func(string, string) string, getEnvAsInt func(string, int) int) RabbitMQConfig {
	return RabbitMQConfig{
		Host:              getEnv("RABBITMQ_HOST", "localhost"),
		Port:              getEnvAsInt("RABBITMQ_PORT", 5672),
		User:              getEnv("RABBITMQ_USER", "guest"),
		Password:          getEnv("RABBITMQ_PASSWORD", "guest"),
		VHost:             getEnv("RABBITMQ_VHOST", "/"),
		ConnectionName:    getEnv("RABBITMQ_CONNECTION_NAME", "notification-system"),
		Heartbeat:         time.Duration(getEnvAsInt("RABBITMQ_HEARTBEAT", 60)) * time.Second,
		ConnectionTimeout: time.Duration(getEnvAsInt("RABBITMQ_CONNECTION_TIMEOUT", 30)) * time.Second,
	}
}
