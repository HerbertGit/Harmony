package api

import (
	"errors"
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/harmony/internal/data"
)

type UsersApi struct {
	config *data.Config
}

func CreateUsersApi(confg *data.Config) *UsersApi {
	return &UsersApi{
		config: confg,
	}
}

type UserAddPayload struct {
	UserId string `json:"username"`
	Role   string `json:"role"`
}

func (p *UserAddPayload) FromTokenString(token jwt.MapClaims) error {
	userId, ok := token["username"].(string)
	if !ok {
		return errors.New("Missing username")
	}
	role, ok := token["role"].(string)
	if !ok {
		return errors.New("Missing role")
	}

	p.UserId = userId
	p.Role = role

	return nil
}

func (u *UsersApi) createUser(c fiber.Ctx) error {
	var req data.SignedPayload
	if err := c.Bind().JSON(&req); err != nil {
		log.Println(err.Error())
		return c.Status(fiber.StatusBadRequest).JSON(data.NewErrorResponse("Invalid Body"))
	}

	claims, err := u.config.Rooms.VerifyWithKey(req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(data.NewErrorResponse(err.Error()))
	}

	var userAddPayload UserAddPayload
	if err := userAddPayload.FromTokenString(claims); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(data.NewErrorResponse(err.Error()))
	}

	id := u.config.Storage.Add(userAddPayload.UserId, userAddPayload.Role)
	return c.JSON(fiber.Map{
		"id": id,
	})
}

func (u *UsersApi) getUser(c fiber.Ctx) error {
	id := c.Params("id")

	usr := u.config.Storage.Get(id)
	if usr == nil {
		return c.Status(fiber.StatusNotFound).JSON(data.NewErrorResponse("Not found"))
	}

	c.Status(fiber.StatusOK)
	return c.JSON(usr)
}

func (u *UsersApi) listUsers(c fiber.Ctx) error {
	usr := u.config.Storage.List()
	if usr == nil {
		return c.Status(fiber.StatusNotFound).JSON(data.NewErrorResponse("Not found"))
	}

	c.Status(fiber.StatusOK)
	return c.JSON(fiber.Map{"list": usr})
}
