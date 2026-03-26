package data

import (
	"sync"

	"github.com/gofiber/contrib/v3/websocket"
)

type WsClient struct {
	IsClosing bool
	Mu        sync.Mutex
	UserId    string
}

func CreateWsClient(userId string) *WsClient {
	return &WsClient{
		IsClosing: false,
		UserId:    userId,
	}
}

type WebSocketPayload struct {
	Path    string
	Payload string
}

type WebSocketRegisterPayload struct {
	Conn   *websocket.Conn
	UserId string
}
type Config struct {
	Storage    Storage
	Rooms      RoomsStorage
	Presence   PresenceStorage
	Contracts  ContractsStorage
	Clients    map[*websocket.Conn]*WsClient
	Register   chan WebSocketRegisterPayload
	Broadcast  chan WebSocketPayload
	Unregister chan *websocket.Conn
}

func CreateConfig() Config {
	storage := CreateUsersStorage()
	rooms := CreateRoomStorage()
	presence := CreatePresenceStorage()
	contracts := CreateContractStorage()

	config := Config{
		Storage:    storage,
		Rooms:      rooms,
		Presence:   presence,
		Contracts:  contracts,
		Clients:    make(map[*websocket.Conn]*WsClient),
		Register:   make(chan WebSocketRegisterPayload),
		Broadcast:  make(chan WebSocketPayload),
		Unregister: make(chan *websocket.Conn),
	}
	return config
}
