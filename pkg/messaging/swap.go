package messaging

import (
	"context"
	"github.com/nats-io/nats.go"
)

func (m *Messaging) GetSwapMessage(_ context.Context, streamName string, swapHandler nats.MsgHandler) error {
	_, err := m.NatsConnect.Subscribe(streamName, swapHandler)
	if err != nil {
		return err
	}
	return nil
}
