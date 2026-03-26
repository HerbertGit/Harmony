package main

import (
	"flag"
	"log"

	"github.com/harmony/internal/api"
	"github.com/harmony/internal/data"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/static"
)

func main() {
	app := fiber.New()
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowCredentials: true,
	}))

	config := data.CreateConfig()

	api.CreateApiV1(app, config)

	app.Use("/", static.New("./public"))

	addr := flag.String("addr", ":8080", "http service address")
	flag.Parse()

	//TODO: move this to a separate setup file
	log.Println("Generating default keys")
	identifier, _ := config.Rooms.CreateKey()
	log.Println("KeyId: " + identifier.Id)
	log.Println("Key: " + identifier.PrivateKey)

	log.Fatal(app.Listen(*addr))
}
