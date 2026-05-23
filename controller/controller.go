package controller

import (
	"rechat/types"
	"sync"
	"time"
)

type Controller struct {
	broadcastCh  chan types.Message
	registerCh   chan *Client
	deregisterCh chan *Client
	clients      map[string]*Client
	mu           sync.RWMutex
}

func NewController() *Controller {
	return &Controller{
		broadcastCh:  make(chan types.Message),
		registerCh:   make(chan *Client),
		deregisterCh: make(chan *Client),
		clients:      make(map[string]*Client),
	}
}

func (c *Controller) HandleClients() {
	for {
		select {
		case cl := <-c.registerCh:
			c.processRegister(cl)
		case cl := <-c.deregisterCh:
			c.processDeregister(cl)
		case msg := <-c.broadcastCh:
			c.processBroadcast(msg)
		}
	}
}

func (c *Controller) processRegister(cl *Client) {
	c.mu.Lock()
	c.clients[cl.username] = cl
	c.mu.Unlock()
}

func (c *Controller) processDeregister(cl *Client) {
	c.mu.Lock()
	if existing, ok := c.clients[cl.username]; ok && existing == cl {
		delete(c.clients, cl.username)
		close(cl.sendCh)
		c.broadcastCh <- types.Message{
			Author:  "System",
			Content: cl.username + " left the chat",
			SentTs:  time.Now(),
		}
	}
	c.mu.Unlock()
	cl.clientConn.Close()
}

func (c *Controller) processBroadcast(msg types.Message) {
	c.mu.RLock()
	for _, cl := range c.clients {
		cl.sendCh <- msg
	}
	c.mu.RUnlock()
}

func (c *Controller) Register(cl *Client) {
	c.registerCh <- cl
}

func (c *Controller) IsUsernameTaken(username string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	_, ok := c.clients[username]
	return ok
}

func (c *Controller) Deregister(cl *Client) {
	c.deregisterCh <- cl
}

func (c *Controller) Broadcast(msg types.Message) {
	c.broadcastCh <- msg
}
