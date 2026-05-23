package main

import (
	"log"
	"net/http"
	"time"

	"rechat/authn"
	"rechat/controller"
	"rechat/types"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

var wsUpgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func main() {
	ctrl := controller.NewController()
	go ctrl.HandleClients()

	r := mux.NewRouter()
	r.HandleFunc("/", HandleAuth)
	r.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		HandleWebsocket(ctrl, w, r)
	})

	srv := &http.Server{
		Handler: r,
		Addr:    "127.0.0.1:8000",
	}

	log.Println("Listening on http://127.0.0.1:8000")
	log.Fatal(srv.ListenAndServe())
}

func HandleAuth(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "static/index.html")
}

func HandleWebsocket(ctrl *controller.Controller, w http.ResponseWriter, r *http.Request) {
	username := r.URL.Query().Get("username")
	if err := authn.ValidateUsername(username); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if ctrl.IsUsernameTaken(username) {
		http.Error(w, "username already taken", http.StatusConflict)
		return
	}

	wsConn, err := wsUpgrader.Upgrade(w, r, nil)
	if err != nil {
		http.Error(w, "failed to upgrade websocket connection", http.StatusInternalServerError)
		return
	}

	clientConn := controller.NewClientConn(wsConn)
	client := controller.NewClient(username, clientConn, ctrl)
	ctrl.Register(client)
	ctrl.Broadcast(types.Message{
		Author:  "System",
		Content: username + " joined the chat",
		SentTs:  time.Now(),
	})

	go client.SendMsgs()
	go client.RecvMsgs()
}
