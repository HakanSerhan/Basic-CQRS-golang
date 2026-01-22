package database

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/ecommerce-cqrs/pkg/config"
	"github.com/ecommerce-cqrs/pkg/logger"
)

// RedisDB wraps redis.Client with additional functionality
type RedisDB struct {
	client *redis.Client
	logger *logger.Logger
}

// NewRedisDB creates a new Redis connection
func NewRedisDB(ctx context.Context, cfg config.RedisConfig, log *logger.Logger) (*RedisDB, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         cfg.Address(),
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	})

	// Test connection
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	log.Info().
		Str("address", cfg.Address()).
		Msg("Connected to Redis")

	return &RedisDB{
		client: client,
		logger: log,
	}, nil
}

// Client returns the underlying redis client
func (db *RedisDB) Client() *redis.Client {
	return db.client
}

// Close closes the Redis connection
func (db *RedisDB) Close() error {
	db.logger.Info().Msg("Closing Redis connection")
	return db.client.Close()
}

// Ping checks database connectivity
func (db *RedisDB) Ping(ctx context.Context) error {
	return db.client.Ping(ctx).Err()
}

// HealthCheck performs a health check
func (db *RedisDB) HealthCheck(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return db.Ping(ctx)
}

// Set sets a key-value pair with optional expiration
func (db *RedisDB) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}
	return db.client.Set(ctx, key, data, expiration).Err()
}

// Get gets a value by key
func (db *RedisDB) Get(ctx context.Context, key string, dest interface{}) error {
	data, err := db.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return fmt.Errorf("key not found: %s", key)
		}
		return fmt.Errorf("failed to get key: %w", err)
	}
	return json.Unmarshal(data, dest)
}

// GetString gets a string value by key
func (db *RedisDB) GetString(ctx context.Context, key string) (string, error) {
	return db.client.Get(ctx, key).Result()
}

// SetString sets a string value
func (db *RedisDB) SetString(ctx context.Context, key, value string, expiration time.Duration) error {
	return db.client.Set(ctx, key, value, expiration).Err()
}

// Delete deletes keys
func (db *RedisDB) Delete(ctx context.Context, keys ...string) error {
	return db.client.Del(ctx, keys...).Err()
}

// Exists checks if keys exist
func (db *RedisDB) Exists(ctx context.Context, keys ...string) (int64, error) {
	return db.client.Exists(ctx, keys...).Result()
}

// Expire sets expiration on a key
func (db *RedisDB) Expire(ctx context.Context, key string, expiration time.Duration) error {
	return db.client.Expire(ctx, key, expiration).Err()
}

// TTL gets the time to live for a key
func (db *RedisDB) TTL(ctx context.Context, key string) (time.Duration, error) {
	return db.client.TTL(ctx, key).Result()
}

// Incr increments a key
func (db *RedisDB) Incr(ctx context.Context, key string) (int64, error) {
	return db.client.Incr(ctx, key).Result()
}

// Decr decrements a key
func (db *RedisDB) Decr(ctx context.Context, key string) (int64, error) {
	return db.client.Decr(ctx, key).Result()
}

// HSet sets a hash field
func (db *RedisDB) HSet(ctx context.Context, key, field string, value interface{}) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}
	return db.client.HSet(ctx, key, field, data).Err()
}

// HGet gets a hash field
func (db *RedisDB) HGet(ctx context.Context, key, field string, dest interface{}) error {
	data, err := db.client.HGet(ctx, key, field).Bytes()
	if err != nil {
		if err == redis.Nil {
			return fmt.Errorf("field not found: %s.%s", key, field)
		}
		return fmt.Errorf("failed to get hash field: %w", err)
	}
	return json.Unmarshal(data, dest)
}

// HGetAll gets all fields of a hash
func (db *RedisDB) HGetAll(ctx context.Context, key string) (map[string]string, error) {
	return db.client.HGetAll(ctx, key).Result()
}

// HDel deletes hash fields
func (db *RedisDB) HDel(ctx context.Context, key string, fields ...string) error {
	return db.client.HDel(ctx, key, fields...).Err()
}

// LPush prepends values to a list
func (db *RedisDB) LPush(ctx context.Context, key string, values ...interface{}) error {
	return db.client.LPush(ctx, key, values...).Err()
}

// RPush appends values to a list
func (db *RedisDB) RPush(ctx context.Context, key string, values ...interface{}) error {
	return db.client.RPush(ctx, key, values...).Err()
}

// LRange gets a range of elements from a list
func (db *RedisDB) LRange(ctx context.Context, key string, start, stop int64) ([]string, error) {
	return db.client.LRange(ctx, key, start, stop).Result()
}

// SAdd adds members to a set
func (db *RedisDB) SAdd(ctx context.Context, key string, members ...interface{}) error {
	return db.client.SAdd(ctx, key, members...).Err()
}

// SMembers gets all members of a set
func (db *RedisDB) SMembers(ctx context.Context, key string) ([]string, error) {
	return db.client.SMembers(ctx, key).Result()
}

// SIsMember checks if member is in a set
func (db *RedisDB) SIsMember(ctx context.Context, key string, member interface{}) (bool, error) {
	return db.client.SIsMember(ctx, key, member).Result()
}

// SetNX sets a key only if it doesn't exist (useful for distributed locks)
func (db *RedisDB) SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return false, fmt.Errorf("failed to marshal value: %w", err)
	}
	return db.client.SetNX(ctx, key, data, expiration).Result()
}

// AcquireLock tries to acquire a distributed lock
func (db *RedisDB) AcquireLock(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	return db.client.SetNX(ctx, "lock:"+key, "1", ttl).Result()
}

// ReleaseLock releases a distributed lock
func (db *RedisDB) ReleaseLock(ctx context.Context, key string) error {
	return db.client.Del(ctx, "lock:"+key).Err()
}

// Publish publishes a message to a channel
func (db *RedisDB) Publish(ctx context.Context, channel string, message interface{}) error {
	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}
	return db.client.Publish(ctx, channel, data).Err()
}

// Subscribe subscribes to channels
func (db *RedisDB) Subscribe(ctx context.Context, channels ...string) *redis.PubSub {
	return db.client.Subscribe(ctx, channels...)
}


