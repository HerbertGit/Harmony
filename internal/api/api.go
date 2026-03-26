package api

import (
	"encoding/json"
	"log"
	"slices"
	"strconv"
	"sync"

	"github.com/gofiber/contrib/v3/websocket"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/harmony/internal/data"
)

type client struct {
	isClosing bool
	mu        sync.Mutex
	userId    string
}

func CreateApiV1(app *fiber.App, config data.Config) {
	Protected := CreateAuthMiddleware(&config.Rooms)

	go runHub(&config)

	authApi := CreateAuthApi(&config)
	authGroup := app.Group("auth")
	authGroup.Post("/sign-in", authApi.signIn)

	usersApi := CreateUsersApi(&config)
	usersGroup := app.Group("users")
	usersGroup.Post("/", usersApi.createUser)
	usersGroup.Get("/:id", usersApi.getUser)
	usersGroup.Get("/", usersApi.listUsers)

	keysApi := CreateKeysApi(&config)
	keysGroup := app.Group("/keys", Protected)
	keysGroup.Post("/", keysApi.createKey)

	contractsApi := CreateContractsApi(&config)
	contractsGroup := app.Group("/contracts", Protected)
	contractsGroup.Get("/", contractsApi.listContracts)
	contractsGroup.Post("/", contractsApi.createContract)

	roomsApi := CreateRoomsApi(&config)
	roomGroup := app.Group("/rooms", Protected)
	roomGroup.Get("/", roomsApi.listRooms)
	roomGroup.Post("/", roomsApi.createRoom)
	roomGroup.Put(":id", roomsApi.updateRoom)
	roomGroup.Post(":id/join", roomsApi.joinRoom)
	roomGroup.Post(":id/leave", roomsApi.leaveRoom)

	app.Use("/ws", func(c fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) { // Returns true if the client requested upgrade to the WebSocket protocol
			return c.Next()
		}
		return c.SendStatus(fiber.StatusUpgradeRequired)
	})

	app.Get("/ws", Protected, websocket.New(func(c *websocket.Conn) {
		// When the function returns, unregister the client and close the connection
		defer func() {
			config.Unregister <- c
			c.Close()
		}()

		author := c.Locals("username").(string)
		authorId := c.Locals("userID").(string)
		log.Println(authorId)
		log.Println(author)
		// Register the client
		config.Register <- data.WebSocketRegisterPayload{
			Conn:   c,
			UserId: authorId,
		}

		for {
			messageType, message, err := c.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					log.Println("read error:", err)
				}

				return // Calls the deferred function, i.e. closes the connection on error
			}

			if messageType == websocket.TextMessage {
				var msg data.Message
				err := json.Unmarshal(message, &msg)
				// Middleware stores the parsed token under the "user" key
				msg.Id = uuid.NewString()
				msg.Author = author
				msg.Path = "/room/" + msg.RoomId + "/all"
				room := config.Rooms.Get(msg.RoomId)
				if room == nil {
					log.Println("Room doesnt exist")
					continue
				}

				if len(room.Contracts) > 0 {
					contractIndex := slices.IndexFunc(room.Contracts, func(c data.Contract) bool {
						return c.ForType == msg.Type
					})
					if contractIndex == -1 {
						log.Println("No contract matches message type " + msg.Type)
						continue
					} else {
						contract := room.Contracts[contractIndex]
						valid := contract.Validate(msg.Data)

						if valid != nil {
							for cErr := range len(valid) {
								log.Println(valid[cErr])
							}
							continue
						}
					}

				}

				if err != nil {
					log.Println("Invalid payload")
				} else {
					content, err := json.Marshal(msg)

					if err == nil {
						config.Broadcast <- data.WebSocketPayload{
							Payload: string(content),
							Path:    msg.Path,
						}
					}
				}
			} else {
				log.Println("websocket message received of type", messageType)
			}
		}
	}))
}

func runHub(config *data.Config) {
	for {
		select {
		case connection := <-config.Register:
			config.Clients[connection.Conn] = data.CreateWsClient(connection.UserId)
			log.Println("connection registered")

		case message := <-config.Broadcast:
			log.Println("message received:", message)
			subscribers := config.Presence.GetSubscribers(message.Path)
			log.Println("Subscribers count" + strconv.Itoa(len(subscribers)))
			for _, connection := range subscribers {
				c := config.Clients[connection]
				// Send the message to all clients
				go func(connection *websocket.Conn, c *data.WsClient) { // send to each client in parallel so we don't block on a slow client
					c.Mu.Lock()
					defer c.Mu.Unlock()
					if c.IsClosing {
						return
					}
					if err := connection.WriteMessage(websocket.TextMessage, []byte(message.Payload)); err != nil {
						c.IsClosing = true
						log.Println("write error:", err)

						connection.WriteMessage(websocket.CloseMessage, []byte{})
						connection.Close()
						config.Unregister <- connection
					}
				}(connection, c)
			}

		case connection := <-config.Unregister:
			delete(config.Clients, connection)
			//TODO: emit unsubscribe event after disconnet
		}
	}
}
