package storage

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
)

// SaveSwapMessage Save swap message
func (s *Store) SaveSwapMessage(ctx context.Context, txHash string, swapData []byte) error {
	if swapData == nil {
		return fmt.Errorf("Cannot save swap message, received nil slice")
	}
	if txHash == "" {
		return fmt.Errorf("Cannot save swap message, received txHash empty string")
	}

	// TODO add TTL
	err := s.redisConnect.Set(ctx, txHash, swapData, 5999).Err()
	if err != nil {
		return err
	}

	return nil
}

func (s *Store) GetSwapMessage(ctx context.Context, txHash string) (string, error) {
	swapMessage, err := s.redisConnect.Get(ctx, txHash).Result()
	if err == redis.Nil {
		return swapMessage, nil
	} else {
		return swapMessage, err
	}
}
