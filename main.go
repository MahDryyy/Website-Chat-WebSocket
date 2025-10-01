package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type Room struct {
	clients map[*websocket.Conn]bool
	mutex   sync.RWMutex
	name    string
}

type Message struct {
	Type      string `json:"type"`
	Content   string `json:"content"`
	Room      string `json:"room"`
	Timestamp string `json:"timestamp"`
	UserID    string `json:"user_id,omitempty"`
	FromSelf  bool   `json:"from_self,omitempty"`
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {

		return true
	},
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

var rooms = make(map[string]*Room)
var roomMessages = make(chan Message, 100)

func serveHome(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

func handleConnections(w http.ResponseWriter, r *http.Request) {
	roomName := r.URL.Query().Get("room")
	if roomName == "" {
		http.Error(w, "Room name required", http.StatusBadRequest)
		return
	}

	room, exists := rooms[roomName]
	if !exists {
		http.Error(w, "Room not found", http.StatusNotFound)
		return
	}

	room.mutex.RLock()
	if len(room.clients) >= 10 {
		room.mutex.RUnlock()
		http.Error(w, "Room is full", http.StatusForbidden)
		return
	}
	room.mutex.RUnlock()

	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	defer ws.Close()

	ws.SetReadDeadline(time.Now().Add(300 * time.Second))
	ws.SetPongHandler(func(string) error {
		ws.SetReadDeadline(time.Now().Add(300 * time.Second))
		return nil
	})

	ws.SetPingHandler(func(data string) error {
		return ws.WriteControl(websocket.PongMessage, []byte(data), time.Now().Add(10*time.Second))
	})

	room.mutex.Lock()
	room.clients[ws] = true
	room.mutex.Unlock()

	welcomeMsg := Message{
		Type:      "system",
		Content:   "Selamat datang di room " + roomName + "!",
		Room:      roomName,
		Timestamp: time.Now().Format("15:04:05"),
	}
	welcomeBytes, _ := json.Marshal(welcomeMsg)
	ws.WriteMessage(websocket.TextMessage, welcomeBytes)

	joinMsg := Message{
		Type:      "system",
		Content:   "User baru bergabung ke room",
		Room:      roomName,
		Timestamp: time.Now().Format("15:04:05"),
	}
	roomMessages <- joinMsg

	defer func() {
		room.mutex.Lock()
		delete(room.clients, ws)
		room.mutex.Unlock()

		leaveMsg := Message{
			Type:      "system",
			Content:   "User meninggalkan room",
			Room:      roomName,
			Timestamp: time.Now().Format("15:04:05"),
		}
		roomMessages <- leaveMsg
	}()

	for {
		_, msgBytes, err := ws.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure, websocket.CloseNoStatusReceived) {
				log.Printf("WebSocket read error: %v", err)
			}
			break
		}

		var msg Message
		if err := json.Unmarshal(msgBytes, &msg); err != nil {

			msg = Message{
				Type:      "message",
				Content:   string(msgBytes),
				Room:      roomName,
				Timestamp: time.Now().Format("15:04:05"),
			}
		}

		msg.Room = roomName
		if msg.Timestamp == "" {
			msg.Timestamp = time.Now().Format("15:04:05")
		}

		if msg.Type == "message" {
			msg.FromSelf = false
		}

		roomMessages <- msg
	}
}

func handleRoomMessages() {
	for {
		msg := <-roomMessages
		room, exists := rooms[msg.Room]
		if !exists {
			continue
		}

		msgBytes, err := json.Marshal(msg)
		if err != nil {
			log.Printf("Error marshaling message: %v", err)
			continue
		}

		room.mutex.RLock()
		for client := range room.clients {
			err := client.WriteMessage(websocket.TextMessage, msgBytes)
			if err != nil {
				log.Printf("Error sending message: %v", err)
				client.Close()
				delete(room.clients, client)
			}
		}
		room.mutex.RUnlock()
	}
}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "healthy",
		"time":   time.Now().Format(time.RFC3339),
		"rooms":  len(rooms),
	})
}

func getPort() string {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	return port
}

func main() {

	for i := 1; i <= 10; i++ {
		roomName := fmt.Sprintf("room%d", i)
		rooms[roomName] = &Room{
			clients: make(map[*websocket.Conn]bool),
			name:    roomName,
		}
	}

	go handleRoomMessages()

	http.HandleFunc("/", serveHome)
	http.HandleFunc("/ws", handleConnections)
	http.HandleFunc("/health", healthCheck)

	port := getPort()
	log.Printf("Server starting on port %s", port)
	log.Printf("Available rooms: %d", len(rooms))

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal("Server error:", err)
	}
}
