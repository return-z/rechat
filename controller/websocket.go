package controller

import (
	"rechat/types"

	"github.com/gorilla/websocket"
)

type ClientConn struct {
	conn *websocket.Conn
}

func NewClientConn(conn *websocket.Conn) *ClientConn {
	return &ClientConn{conn: conn}
}

func (c *ClientConn) SendMsg(msg types.Message) error {
	return c.conn.WriteJSON(msg)
}

func (c *ClientConn) RecvMsg() (types.Message, error) {
	var msg types.Message
	err := c.conn.ReadJSON(&msg)
	return msg, err
}

func (c *ClientConn) Close() {
	_ = c.conn.Close()
}
