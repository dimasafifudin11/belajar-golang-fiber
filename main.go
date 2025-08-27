package main

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New(fiber.Config{
		IdleTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		ReadTimeout:  5 * time.Second,
		Prefork:      true,
	})

	app.Use("/api", func(ctx *fiber.Ctx) error {
		fmt.Println("I'm Middleware Before Processing Request")
		err := ctx.Next()
		fmt.Println("I'm Middleware After Processing Request")
		return err
	})

	app.Get("/", func(ctx *fiber.Ctx) error {
		return ctx.SendString("Hello World")
	})

	if fiber.IsChild() {
		fmt.Println("I'm Child Process")
	} else {
		fmt.Println("I'm Parent Process")
	}

	err := app.Listen("localhost:3000")
	if err != nil {
		panic(err)
	}
}
