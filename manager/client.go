package manager

import (
	"sync"
	"time"

	"rechat/types"
)

type Client struct {
	username   string
	clientConn *ClientConn
	sendCh     chan types.Message
	closeCh    chan struct{}
	closeOnce  sync.Once
	controller *Controller
}

func NewClient(username string, conn *ClientConn, controller *Controller) *Client {
	return &Client{
		username:   username,
		clientConn: conn,
		sendCh:     make(chan types.Message, 16),
		closeCh:    make(chan struct{}),
		controller: controller,
	}
}

func (c *Client) HandleClient() {
	defer c.clientConn.Close()
	defer c.controller.Broadcast(types.Message{
		Author:  "System",
		Content: c.username + " left the chat",
		SentTs:  time.Now(),
	})

	go c.sendMsgs()
	go c.recvMsgs()
	<-c.closeCh
}

func (c *Client) sendMsgs() {
	for msg := range c.sendCh {
		if err := c.clientConn.SendMsg(msg); err != nil {
			c.controller.Deregister(c)
			return
		}
	}
}

func (c *Client) recvMsgs() {
	for {
		msg, err := c.clientConn.RecvMsg()
		if err != nil {
			c.controller.Deregister(c)
			return
		}
		msg.Author = c.username
		msg.SentTs = time.Now()
		c.controller.Broadcast(msg)
	}
}

func (c *Client) Close() {
	c.closeOnce.Do(func() {
		close(c.closeCh)
		close(c.sendCh)
	})
}
