package api

import (
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/harmony/internal/data"
)

type RoomsApi struct {
	config *data.Config
}

func CreateRoomsApi(confg *data.Config) *RoomsApi {
	return &RoomsApi{
		config: confg,
	}
}

type UpdateRoomRequest struct {
	Name    string   `json:"name"    validate:"omitempty"`
	Members []string `json:"members" validate:"omitempty"`
}

func (r *RoomsApi) listRooms(c fiber.Ctx) error {
	userId := c.Locals("userID").(string)
	roomList := r.config.Rooms.List(userId)

	return c.JSON(fiber.Map{
		"list": roomList,
	})
}

func (r *RoomsApi) createRoom(c fiber.Ctx) error {
	req := new(data.CreateRoomReq)
	currUserId := c.Locals("userID").(string)

	if err := c.Bind().JSON(req); err != nil {
		return c.JSON(data.NewErrorResponse(err.Error()))
	}
	log.Println("Creating with members", req.Members)
	users := r.config.Storage.GetByIds(req.Members)
	log.Println("Found users", users)

	contractList := r.config.Contracts.GetByIds(req.Contracts)

	r.config.Rooms.Add(req.Name, users, contractList)

	all := r.config.Rooms.ListAll()
	log.Println("new list", all)

	return c.JSON(fiber.Map{
		"success": true,
		"users":   users,
		"curr":    currUserId,
	})
}

func (r *RoomsApi) updateRoom(c fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(data.NewErrorResponse("Room id required"))
	}
	var req UpdateRoomRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(data.NewErrorResponse("Invalid Body"))
	}
	log.Println("body received:", req.Members)

	members := r.config.Storage.GetByIds(req.Members)
	r.config.Rooms.SetUsers(id, members)

	return c.JSON(data.NewOkResponse())
}

func (r *RoomsApi) joinRoom(c fiber.Ctx) error {
	authorId := c.Locals("userID").(string)
	roomId := c.Params("id")

	for conn, client := range r.config.Clients {
		if client.UserId == authorId {
			r.config.Presence.JoinChannel("/room/"+roomId+"/all", conn)
			return c.JSON(data.NewOkResponse())
		}
	}

	c.Status(fiber.StatusBadRequest)
	return c.JSON(data.NewErrorResponse("Websocket connection not established"))
}

func (r *RoomsApi) leaveRoom(c fiber.Ctx) error {
	authorId := c.Locals("userID").(string)
	roomId := c.Params("id")

	for conn, client := range r.config.Clients {
		if client.UserId == authorId {
			r.config.Presence.LeaveChannel("/room/"+roomId+"/all", conn)
			return c.JSON(data.NewOkResponse())
		}
	}

	c.Status(fiber.StatusBadRequest)
	return c.JSON(data.NewErrorResponse("Websocket connection not established"))
}
