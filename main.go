package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"rechat/authn"
	"rechat/manager"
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
	manager := manager.NewManager()
	defaultRoom, err := manager.CreateRoom("general")
	if err != nil {
		log.Fatalf("failed to create the default room: %v", err)
		return
	}
	go defaultRoom.Ctrl.HandleClients()

	r := mux.NewRouter()
	r.HandleFunc("/", HandleAuth)
	r.HandleFunc("/rooms", func(w http.ResponseWriter, r *http.Request) {
		HandleRooms(manager, w, r)
	})
	r.HandleFunc("/{room}/ws", func(w http.ResponseWriter, r *http.Request) {
		HandleWebsocket(manager, w, r)
	})
	r.HandleFunc("/{room}/leave", func(w http.ResponseWriter, r *http.Request) {
		HandleLeaveRoom(manager, w, r)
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

func HandleRooms(m *manager.Manager, w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		roomNames := m.GetAllRooms()
		w.Header().Set("Content-Type", "application/json")
		rooms := types.Rooms{Rooms: roomNames}
		b, err := json.Marshal(rooms)
		if err != nil {
			http.Error(w, "failed to marshal rooms", http.StatusInternalServerError)
			return
		}
		_, err = w.Write(b)
		if err != nil {
			http.Error(w, "failed to write json", http.StatusInternalServerError)
			return
		}
	case "POST":
		if err := r.ParseForm(); err != nil {
			http.Error(w, "failed to parse form", http.StatusBadRequest)
			return
		}
		roomName := strings.TrimSpace(r.FormValue("roomName"))
		room, err := m.CreateRoom(roomName)
		if err != nil {
			if roomName == "" {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		go room.Ctrl.HandleClients()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		rooms := types.Rooms{Rooms: []string{roomName}}
		if err := json.NewEncoder(w).Encode(rooms); err != nil {
			http.Error(w, "failed to write json", http.StatusInternalServerError)
			return
		}
	}
}

func HandleWebsocket(m *manager.Manager, w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	roomName := vars["room"]
	room, ok := m.GetRoom(roomName)
	if !ok || room.Ctrl == nil {
		http.Error(w, "invalid room", http.StatusNotFound)
		return
	}

	username := r.URL.Query().Get("username")
	if err := authn.ValidateUsername(username); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if room.Ctrl.IsUsernameTaken(username) {
		http.Error(w, "username already taken", http.StatusConflict)
		return
	}

	wsConn, err := wsUpgrader.Upgrade(w, r, nil)
	if err != nil {
		http.Error(w, "failed to upgrade websocket connection", http.StatusInternalServerError)
		return
	}

	clientConn := manager.NewClientConn(wsConn)
	client := manager.NewClient(username, clientConn, room.Ctrl)
	room.Ctrl.Register(client)
	room.Ctrl.Broadcast(types.Message{
		Author:  "System",
		Content: username + " joined the chat",
		SentTs:  time.Now(),
	})

	go client.SendMsgs()
	go client.RecvMsgs()
}

func HandleLeaveRoom(m *manager.Manager, w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	vars := mux.Vars(r)
	roomName := vars["room"]
	room, ok := m.GetRoom(roomName)
	if !ok || room.Ctrl == nil {
		http.Error(w, "invalid room", http.StatusNotFound)
		return
	}

	username := r.URL.Query().Get("username")
	if err := authn.ValidateUsername(username); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	client, err := room.Ctrl.GetClientByName(username)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	room.Ctrl.Deregister(client)
	w.WriteHeader(http.StatusNoContent)
}
