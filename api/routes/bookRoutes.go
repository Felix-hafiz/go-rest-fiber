package routes

import (
	"github.com/Felix-hafiz/go-rest-fiber/api/controllers"
	"github.com/Felix-hafiz/go-rest-fiber/pkg/book"
	"github.com/gofiber/fiber/v2"
)

func BookRouter(app *fiber.App, service book.Service) {
	app.Get("/books", controllers.GetBooks(service))
	app.Get("/books/:id", controllers.GetBookByID(service))
	app.Put("/books/:id", controllers.PutBook(service))
	app.Delete("/books/:id", controllers.DeleteBook(service))
	app.Post("/books", controllers.PostBook(service))
}
