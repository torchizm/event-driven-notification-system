package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gofiber/fiber/v3"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	app := fiber.New()

	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("Works fine!")
	})

	address := fmt.Sprintf("0.0.0.0:%s", os.Getenv("PORT"))
	log.Fatal(app.Listen(address))
}
