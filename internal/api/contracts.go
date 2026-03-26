package api

import (
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/harmony/internal/data"
)

type ContractsApi struct {
	config *data.Config
}

func CreateContractsApi(confg *data.Config) *ContractsApi {
	return &ContractsApi{
		config: confg,
	}
}

type CreateContractRequest struct {
	ForType string `json:"forType"`
	Schema  string `json:"schema"`
}

func (c *ContractsApi) listContracts(ctx fiber.Ctx) error {
	contractsList := c.config.Contracts.List()

	return ctx.JSON(fiber.Map{
		"list": contractsList,
	})
}

func (c *ContractsApi) createContract(ctx fiber.Ctx) error {
	var req CreateContractRequest
	if err := ctx.Bind().JSON(&req); err != nil {
		log.Println(err.Error())
		return ctx.Status(fiber.StatusBadRequest).JSON(data.NewErrorResponse("Invalid body"))
	}

	id, err := c.config.Contracts.Add(req.ForType, req.Schema)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(data.NewErrorResponse("Schema with given type already exists"))
	}

	return ctx.JSON(fiber.Map{
		"success": true,
		"id":      id,
	})
}
