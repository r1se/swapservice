package app

import (
	"context"
	"net/http"
	phLog "swapservice/internal/logger"
)

// serveWs upgrade client from http to ws connection and set client info
func serveWs(hub *Hub, w http.ResponseWriter, r *http.Request) {
	// Get main info for ws connection
	// TODO user name?
	userName := ""
	hub.logger.Infof("Start ws client for user: %v", userName)

	//Websocket start work
	upgrader.CheckOrigin = func(r *http.Request) bool { return true }
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		hub.logger.Errorf("serveWs: Error for upgrade connection error %v", err)
		hub.logger.Infof("error Header %v", r.Header)
		return
	}

	wsClient := &Client{hub: hub, userConn: conn, send: make(chan []byte), ctx: context.Background()}
	go wsClient.writePump()          //write pump to client
	go wsClient.readPump()           //read pump from client
	go wsClient.readNatsMessage(hub) // read message from nats to send client

}

// NewHub hub for ws connection
func NewHub(logger phLog.Logger, store Store, natsBus Messaging, dedup *Deduplication) *Hub {
	return &Hub{
		broadcast:  make(chan []byte),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		clients:    make(map[*Client]bool),
		logger:     logger,
		storage:    store,
		messaging:  natsBus,
		dedup:      dedup,
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register: //Register client
			h.clients[client] = true
		case client := <-h.unregister: //Unregister client
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
		case message := <-h.broadcast:
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					h.logger.Warnln("Hub closed connect by default in select for user: %v", client)
					close(client.send)
					delete(h.clients, client)
				}
			}
		}
	}
}
