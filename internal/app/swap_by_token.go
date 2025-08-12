package app

import (
	"context"
	"encoding/json"
	"fmt"
	swapservice "swapservice/protofile"
)

// GetSwapByToken retrieves a swap record from Redis using the provided token.
//
// Parameters:
//   - ctx: context.Context for request cancellation and timeouts
//   - request: SwapTokenRequest containing the token to look up
//
// Returns:
//   - *SwapTokenResponse: The swap record if found
//   - error: Returns an error if:
//   - The token is empty (ErrInvalidArgument)
//   - The record is not found in Redis
//   - There's a JSON unmarshaling error
//   - Any other Redis-related error occurs
//
// The function uses the Redis key pattern "swap:token:<token>" to look up the record.
// The record is expected to be stored as a JSON-encoded string in Redis.
func (b Backend) GetSwapByToken(ctx context.Context, request *swapservice.SwapTokenRequest) (*swapservice.SwapTokenResponse, error) {
	if request.Token == "" {
		return nil, fmt.Errorf("Token is required")
	}

	retSwap := b.redisClient.Get(ctx, fmt.Sprintf("swap:token:%s", request.Token))
	retBytes, err := retSwap.Bytes()
	if err != nil {
		return nil, err
	}

	res := &swapservice.SwapTokenResponse{}
	err = json.Unmarshal(retBytes, res)
	if err != nil {
		return nil, err
	}
	return res, nil
}
