package app

import (
	"bytes"
	"context"
	"errors"
	"github.com/gorilla/websocket"
	"github.com/nats-io/nats.go"
	"io"
	"time"
)

// writePump and readPump pumps messages from the hub to the client websocket connection.
func (c *Client) writePump() {
	// Set write ws connect
	var sendConnect *websocket.Conn
	sendConnect = c.userConn
	if sendConnect == nil {
		c.hub.logger.Errorf("Send connect for user %v is nil", c.userConn)
	}
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		c.wsMu.Lock()
		ticker.Stop()
		sendConnect.Close()
		c.wsMu.Unlock()
	}()
	for {
		select {
		case message, ok := <-c.send:
			c.wsMu.Lock()
			sendConnect.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				sendConnect.WriteMessage(websocket.CloseMessage, []byte{})
				c.wsMu.Unlock()
				return
			}

			w, err := sendConnect.NextWriter(websocket.TextMessage)
			if err != nil {
				c.hub.logger.Errorf("Send write connect for user %v, NextWriter error %v", c.userConn, err)
				c.wsMu.Unlock()
				return
			}
			_, err = w.Write(message)
			if err != nil {
				c.wsMu.Unlock()
				c.hub.logger.Errorf("Send write message for user %v, NextWriter error %v", c.userConn, err)
				return
			}

			// Add queued messages to the current websocket message.
			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write(newline)
				w.Write(<-c.send)
			}
			if wsErr := w.Close(); wsErr != nil {
				c.wsMu.Unlock()
				return
			}
			c.wsMu.Unlock()
		case <-ticker.C:
			c.wsMu.Lock()
			sendConnect.SetWriteDeadline(time.Now().Add(writeWait))
			if err := sendConnect.WriteMessage(websocket.PingMessage, nil); err != nil {
				c.wsMu.Unlock()
				return
			}
			c.wsMu.Unlock()
		}
	}
}

func (c *Client) readPump() {
	var readConnect *websocket.Conn
	readConnect = c.userConn
	if readConnect == nil {
		c.hub.logger.Errorf("Send connect for user %v is nil", c.userConn)
	}

	defer func() {
		c.wsMu.Lock()
		c.hub.unregister <- c
		readConnect.Close()
		c.wsMu.Unlock()
	}()

	readConnect.SetReadLimit(maxMessageSize)
	err := readConnect.SetReadDeadline(time.Now().Add(pongWait))
	if err != nil {
		c.hub.logger.Errorf("swapservice/wsConnect: set read dead line error: %v", err)
	}
	readConnect.SetPongHandler(func(string) error {
		err := readConnect.SetReadDeadline(time.Now().Add(pongWait))
		if err != nil {
			return err
		}
		return nil
	})

	for {
		c.wsMu.RLock()
		_, message, wsErr := readConnect.ReadMessage()
		if wsErr != nil {
			if !errors.Is(wsErr, io.EOF) && !websocket.IsCloseError(wsErr, websocket.CloseNormalClosure, websocket.CloseGoingAway, websocket.CloseAbnormalClosure, websocket.CloseNoStatusReceived) {
				c.hub.logger.Errorf("swapservice/wsConnect: FAILED read from websocket, error: %v.", wsErr)
			}
			c.wsMu.RUnlock()
			break
		}
		c.wsMu.RUnlock()
		// Message logic
		message = bytes.TrimSpace(bytes.Replace(message, newline, space, -1))
		if len(message) != 0 {
			c.SwapLogic(message, c.send)
		}
	}
}

// readNatsMessage get information from external source
func (c *Client) readNatsMessage(clientHub *Hub) {
	streamName := "swap_topic"
	c.hub.logger.Infof("Start read NATS swap info from %v", streamName)
	err := c.hub.messaging.GetSwapMessage(context.Background(), streamName, func(m *nats.Msg) {
		go func(swapMsgNats *nats.Msg) {
			if len(swapMsgNats.Data) > 0 {
				go c.SwapLogic(swapMsgNats.Data, c.hub.broadcast)

			} else {
				c.hub.logger.Warnln("Message from nats is empty")
			}
		}(m)
	})
	if err != nil {
		c.hub.logger.Errorf("Get error on stream %v. Error is %v", streamName, err)
	}
}
