package main

import (
	"log"
	"os"

	"github.com/Felix-hafiz/go-rest-fiber/api/routes"
	"github.com/Felix-hafiz/go-rest-fiber/pkg/book"
	"github.com/Felix-hafiz/go-rest-fiber/pkg/entities"
	"github.com/Felix-hafiz/go-rest-fiber/pkg/utils"

	"github.com/gofiber/fiber/v2"
)

func main() {

	utils.LoadEnv()

	db := utils.DatabaseConnection()
	err := db.AutoMigrate(&entities.Book{})
	if err != nil {
		panic("Error migrating database")
	}

	bookRepo := book.NewBookRepository(db)
	bookService := book.NewBookService(bookRepo)

	app := fiber.New()

	routes.BookRouter(app, bookService)

	app.Use(func(c *fiber.Ctx) error {
		return c.SendStatus(404)
	})

	log.Fatal(app.Listen(":" + os.Getenv("PORT")))
}
