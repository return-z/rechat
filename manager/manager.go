package manager

import (
	"fmt"
	"rechat/types"
	"sort"
	"strings"
	"sync"
	"time"
)

type Manager struct {
	rooms map[string]*Room
	mu    sync.RWMutex
}

func NewManager() *Manager {
	return &Manager{
		rooms: make(map[string]*Room),
	}
}

func (m *Manager) CreateRoom(name string) (*Room, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("room name is required")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.rooms[name]; ok {
		return nil, fmt.Errorf("room %s already exists", name)
	}
	room := NewRoom(name)
	m.rooms[name] = room
	return room, nil
}

func (m *Manager) GetRoom(name string) (*Room, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	room, ok := m.rooms[name]
	return room, ok
}

func (m *Manager) GetAllRooms() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	roomNames := make([]string, 0, len(m.rooms))
	for name := range m.rooms {
		roomNames = append(roomNames, name)
	}
	sort.Strings(roomNames)
	return roomNames
}

type Room struct {
	name string
	Ctrl *Controller
}

func NewRoom(name string) *Room {
	return &Room{
		name: name,
		Ctrl: NewController(),
	}
}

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
	var leftMsg *types.Message

	c.mu.Lock()
	if existing, ok := c.clients[cl.username]; ok && existing == cl {
		delete(c.clients, cl.username)
		close(cl.sendCh)
		leftMsg = &types.Message{
			Author:  "System",
			Content: cl.username + " left the chat",
			SentTs:  time.Now(),
		}
	}
	c.mu.Unlock()

	if leftMsg != nil {
		c.processBroadcast(*leftMsg)
	}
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

func (c *Controller) GetClientByName(username string) (*Client, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	cl, ok := c.clients[username]
	if !ok {
		return nil, fmt.Errorf("client %s not found", username)
	}
	return cl, nil
}

func (c *Controller) Deregister(cl *Client) {
	c.deregisterCh <- cl
}

func (c *Controller) Broadcast(msg types.Message) {
	c.broadcastCh <- msg
}
