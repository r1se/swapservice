package app

import (
	"context"
	"github.com/gorilla/websocket"
	swLog "swapservice/internal/logger"
	"sync"
	"time"
)

const (
	// Time allowed to write a message to the peer.
	writeWait = 120 * time.Second

	// Time allowed to read the next pong message from the peer.
	pongWait = 240 * time.Second

	// Send pings to peer with this period. Must be less than pongWait.
	pingPeriod = ((pongWait * 9) / 10) + 3

	// Maximum message size allowed from peer.
	maxMessageSize = 51200000
)

var (
	newline = []byte{'\n'}
	space   = []byte{' '}
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

// Client is a middleman between the websocket connection and the hub.
type Client struct {
	hub      *Hub
	userConn *websocket.Conn
	send     chan []byte
	ctx      context.Context
	wsMu     sync.RWMutex
}

// Hub maintains the set of active clients and broadcasts messages to the clients.
type Hub struct {
	// Registered clients.
	clients map[*Client]bool

	// Register/Unregister requests from the clients.
	register   chan *Client
	unregister chan *Client

	// Inbound messages from the clients.
	broadcast chan []byte
	logger    swLog.Logger
	storage   Store
	messaging Messaging
	dedup     *Deduplication
}

// InSwapMessage swap message
type InSwapMessage struct {
	Message struct {
		TokenName string `json:"TokenName,omitempty"`
	} `json:"Message"`
}

type OutSwapMessage struct {
	Msg []OutMessage
}

type OutMessage struct {
	Data *NatsSwapMessage `json:"Data,omitempty"`
}

type NatsSwapMessage struct {
	Who         string  `json:"who"`
	Token       string  `json:"token"`
	Amount      float64 `json:"amount"`
	UsdValue    float64 `json:"usd_value"`
	Side        string  `json:"side"`
	Timestamp   int64   `json:"timestamp"`
	TxHash      string  `json:"txHash"`
	BlockNumber int64   `json:"blockNumber"`
}
