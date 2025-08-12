package app

import (
	"context"
	"github.com/nats-io/nats.go"
	"github.com/redis/go-redis/v9"
	"swapservice/internal/logger"
)

type (
	// Store package
	Store interface {
		SaveSwapMessage(ctx context.Context, txHash string, swapData []byte) error
		GetSwapMessage(ctx context.Context, txHash string) (string, error)
	}

	// Messaging package
	Messaging interface {
		GetSwapMessage(ctx context.Context, streamName string, swapHandler nats.MsgHandler) error
	}
)

// Backend implements the protobuf interface
type Backend struct {
	logger      logger.Logger
	storage     Store
	messaging   Messaging
	redisClient redis.UniversalClient
}

// New initializes a new Backend struct.
func New(log logger.Logger, store Store, messaging Messaging, redisClient redis.UniversalClient) *Backend {
	return &Backend{
		logger:      log,
		storage:     store,
		messaging:   messaging,
		redisClient: redisClient,
	}
}
