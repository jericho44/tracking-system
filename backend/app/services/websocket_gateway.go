package services

import (
	"context"
	"net/http"
	"sync"

	"golang_starter_kit_2025/app/helpers"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for now, in production restrict to frontend URL
	},
}

type Client struct {
	Conn *websocket.Conn
	Send chan []byte
}

type WebSocketGateway struct {
	Clients    map[*Client]bool
	Broadcast  chan []byte
	Register   chan *Client
	Unregister chan *Client
	Redis      *redis.Client
	Mu         sync.Mutex
}

var Gateway *WebSocketGateway

func InitWebSocketGateway() {
	Gateway = &WebSocketGateway{
		Clients:    make(map[*Client]bool),
		Broadcast:  make(chan []byte),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		Redis:      helpers.GetRedisClient(),
	}

	go Gateway.Run()
	go Gateway.SubscribeToRedis()
}

func (g *WebSocketGateway) Run() {
	for {
		select {
		case client := <-g.Register:
			g.Mu.Lock()
			g.Clients[client] = true
			g.Mu.Unlock()
			log.Info().Msg("Client connected to WebSocket")
		case client := <-g.Unregister:
			g.Mu.Lock()
			if _, ok := g.Clients[client]; ok {
				delete(g.Clients, client)
				close(client.Send)
			}
			g.Mu.Unlock()
			log.Info().Msg("Client disconnected from WebSocket")
		case message := <-g.Broadcast:
			g.Mu.Lock()
			for client := range g.Clients {
				select {
				case client.Send <- message:
				default:
					close(client.Send)
					delete(g.Clients, client)
				}
			}
			g.Mu.Unlock()
		}
	}
}

func (g *WebSocketGateway) SubscribeToRedis() {
	ctx := context.Background()
	pubsub := g.Redis.Subscribe(ctx, "realtime:tracking")
	defer pubsub.Close()

	ch := pubsub.Channel()

	for msg := range ch {
		// Broadcast message from Redis to all WebSocket clients
		g.Broadcast <- []byte(msg.Payload)
	}
}

func ServeWebSocket(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Error().Err(err).Msg("Failed to upgrade websocket")
		return
	}

	client := &Client{
		Conn: conn,
		Send: make(chan []byte, 256),
	}

	Gateway.Register <- client

	// Write pump
	go func() {
		defer func() {
			Gateway.Unregister <- client
			client.Conn.Close()
		}()
		for {
			message, ok := <-client.Send
			if !ok {
				client.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := client.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			if err := w.Close(); err != nil {
				return
			}
		}
	}()

	// Read pump (we don't strictly need to read anything for now, but need it to detect disconnects)
	go func() {
		defer func() {
			Gateway.Unregister <- client
			client.Conn.Close()
		}()
		for {
			_, _, err := client.Conn.ReadMessage()
			if err != nil {
				break
			}
		}
	}()
}
