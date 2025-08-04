package redis

import (
	"context"
	"time"
)

// Create or Update key
func SetKey(key string, value string, expiration time.Duration) error {
	err := Rdb.Set(context.Background(), key, value, expiration).Err()
	return err
}

// Read key
func GetKey(key string) (string, error) {
	val, err := Rdb.Get(context.Background(), key).Result()
	return val, err
}

// Delete key
func DeleteKey(key string) error {
	return Rdb.Del(context.Background(), key).Err()
}
