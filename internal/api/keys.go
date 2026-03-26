package api

import (
	"github.com/gofiber/fiber/v3"
	"github.com/harmony/internal/data"
)

type KeysApi struct {
	config *data.Config
}

func CreateKeysApi(confg *data.Config) *KeysApi {
	return &KeysApi{
		config: confg,
	}
}

func (k *KeysApi) createKey(c fiber.Ctx) error {
	identifier, err := k.config.Rooms.CreateKey()

	if err != nil {
		return c.JSON(data.NewErrorResponse(err.Error()))
	}

	return c.JSON(fiber.Map{
		"keyId":      identifier.Id,
		"privateKey": identifier.PrivateKey,
	})
}
