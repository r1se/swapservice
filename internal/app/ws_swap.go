package app

import "encoding/json"

func (c *Client) SwapLogic(msgInByte []byte, chSendMessage chan []byte) {
	// Check deduplication
	dub := c.hub.dedup.isDuplicateMessage(string(msgInByte))
	if !dub {

		// Unmarshal and send to websocket
		swapMsg := &InSwapMessage{}
		msgErr := json.Unmarshal(msgInByte, swapMsg)
		if msgErr != nil {
			c.hub.logger.Errorf("swapservice/SwapLogic: can't unmarshal message %v, error %v", string(msgInByte), msgErr.Error())
		}
		btOutMsg, err := json.Marshal(swapMsg)
		if err != nil {
			c.hub.logger.Errorf("swapservice/SwapLogic: can't marshal message to byte error %v", err.Error())
		}
		// Save to storage
		go c.hub.storage.SaveSwapMessage(c.ctx, swapMsg.Message.TokenName, msgInByte)
		chSendMessage <- btOutMsg
	} else {
		c.hub.logger.Warnln("swapservice/SwapLogic: msg %v is dublicate", string(msgInByte))
	}
}
