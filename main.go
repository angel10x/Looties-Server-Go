package main

import (
	"log"
	"time"

	"backend/api"
	"backend/database"
	"backend/env"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"
)

func init() {
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	err := godotenv.Load()
	if err != nil {
		panic(err)
	}
	env.Set("mainnet-beta")
	database.ConnectDatabases()

}

func main() {

	app := fiber.New(fiber.Config{
		ReadTimeout:  time.Second * 5,
		WriteTimeout: time.Second * 5,
		IdleTimeout:  time.Second * 5,
	})
	app.Use(cors.New())

	apiGroup := app.Group("/api")
	api.SetApiGroup(apiGroup)

	app.Listen(env.GetPort())
}
