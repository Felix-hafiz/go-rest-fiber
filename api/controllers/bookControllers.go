package controllers

import (
	"github.com/Felix-hafiz/go-rest-fiber/api/presenter"
	"github.com/Felix-hafiz/go-rest-fiber/pkg/book"
	"github.com/Felix-hafiz/go-rest-fiber/pkg/entities"
	"github.com/gofiber/fiber/v2"
)

func GetBooks(s book.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {

		res, err := s.FetchBooks()
		if err != nil {
			return c.JSON(fiber.Map{"message": "could not fetch books", "error": err.Error()})
		}

		return c.JSON(fiber.Map{"data": res})

	}
}

func GetBookByID(s book.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {

		id := c.Params("id")

		res, err := s.FetchBookDetails(id)
		if err != nil {
			c.Context().SetStatusCode(fiber.StatusNotFound)
			return c.JSON(fiber.Map{"message": "book not found", "error": err.Error()})
		}

		return c.JSON(fiber.Map{"data": res})

	}
}

func PostBook(s book.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {

		//TODO: validation
		var bookInputs struct {
			Data []presenter.Book
		}

		if err := c.BodyParser(&bookInputs); err != nil {
			c.Context().SetStatusCode(fiber.StatusBadRequest)
			return c.JSON(fiber.Map{"message": "invalid input", "error": err.Error()})
		}

		var books []entities.Book
		for _, input := range bookInputs.Data {
			books = append(books, entities.Book{
				Title:       input.Title,
				Description: input.Description,
				Price:       input.Price,
				Stock:       input.Stock,
			})
		}

		if err := s.AddBook(books); err != nil {
			return c.JSON(fiber.Map{"message": "could not create book", "error": err.Error()})
		}

		return c.JSON(fiber.Map{"message": "book created successfully", "data": books})

	}
}

func PutBook(s book.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id := c.Params("id")

		var bookInput presenter.Book
		if err := c.BodyParser(&bookInput); err != nil {
			c.Context().SetStatusCode(fiber.StatusBadRequest)
			return c.JSON(fiber.Map{"message": "invalid input: ", "error": err.Error()})
		}

		book := entities.Book{
			Title:       bookInput.Title,
			Description: bookInput.Description,
			Price:       bookInput.Price,
			Stock:       bookInput.Stock,
		}

		if err := s.EditBook(id, book); err != nil {
			c.Context().SetStatusCode(fiber.StatusNotFound)
			return c.JSON(fiber.Map{"message": "could not update book", "error": err.Error()})
		}

		return c.JSON(fiber.Map{"message": "book updated successfully"})
	}
}

func DeleteBook(s book.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id := c.Params("id")

		if err := s.RemoveBook(id); err != nil {
			c.Context().SetStatusCode(fiber.StatusNotFound)
			return c.JSON(fiber.Map{"message": "could not delete book", "error": err.Error()})
		}

		return c.JSON(fiber.Map{"message": "book deleted successfully"})
	}

}
