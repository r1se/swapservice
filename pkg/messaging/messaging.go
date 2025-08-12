package messaging

import (
	"github.com/nats-io/nats.go"
	"time"
)

type Messaging struct {
	NatsConnect *nats.Conn
}

func NewMessagingConnect(natsUrl string) (*Messaging, error) {
	natsOpts := nats.Options{
		Url: natsUrl,
		DisconnectedErrCB: func(conn *nats.Conn, err error) {
			conn.Close()
		},
	}

	natsOpts.AllowReconnect = true
	natsOpts.MaxReconnect = -1
	natsOpts.ReconnectWait = 100 * time.Millisecond
	natsOpts.ReconnectBufSize = 1000

	conn, err := natsOpts.Connect()
	if err != nil {
		return nil, err
	}

	return &Messaging{NatsConnect: conn}, nil
}
