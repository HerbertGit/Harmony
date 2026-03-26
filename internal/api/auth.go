package api

import (
	"errors"
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/harmony/internal/data"
)

type AuthApi struct {
	config *data.Config
}

func CreateAuthApi(confg *data.Config) *AuthApi {
	return &AuthApi{
		config: confg,
	}
}

type UserSignInPayload struct {
	UserId string `json:"userId"`
}

func (p *UserSignInPayload) FromTokenString(token jwt.MapClaims) error {
	userId, ok := token["sub"].(string)
	if !ok {
		return errors.New("Missing userId")
	}

	p.UserId = userId

	return nil
}

func (a *AuthApi) signIn(c fiber.Ctx) error {
	var req data.SignedPayload
	if err := c.Bind().JSON(&req); err != nil {
		log.Println(err.Error())
		return c.Status(fiber.StatusBadRequest).JSON(data.NewErrorResponse("Invalid body"))
	}

	claims, err := a.config.Rooms.VerifyWithKey(req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(data.NewErrorResponse(err.Error()))
	}

	var userAddPayload UserSignInPayload
	if err := userAddPayload.FromTokenString(claims); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(data.NewErrorResponse(err.Error()))
	}

	user := a.config.Storage.Get(userAddPayload.UserId)
	if user == nil {
		return c.Status(fiber.StatusBadRequest).JSON(data.NewErrorResponse("User doesn't exist"))
	}

	SetJWTCookie(c, req.Token)

	return c.Status(fiber.StatusOK).JSON(data.NewOkResponse())
}
