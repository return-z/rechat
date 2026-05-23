package controller

import (
	"time"

	"rechat/types"
)

type Client struct {
	username   string
	clientConn *ClientConn
	sendCh     chan types.Message
	controller *Controller
}

func NewClient(username string, conn *ClientConn, controller *Controller) *Client {
	return &Client{
		username:   username,
		clientConn: conn,
		sendCh:     make(chan types.Message, 16),
		controller: controller,
	}
}

func (c *Client) SendMsgs() {
	for msg := range c.sendCh {
		if err := c.clientConn.SendMsg(msg); err != nil {
			c.controller.Deregister(c)
			return
		}
	}
}

func (c *Client) RecvMsgs() {
	for {
		msg, err := c.clientConn.RecvMsg()
		if err != nil {
			c.controller.deregisterCh <- c
			return
		}
		msg.Author = c.username
		msg.SentTs = time.Now()
		c.controller.broadcastCh <- msg
	}
}
