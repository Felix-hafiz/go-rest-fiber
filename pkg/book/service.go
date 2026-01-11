package book

import (
	"github.com/Felix-hafiz/go-rest-fiber/api/presenter"
	"github.com/Felix-hafiz/go-rest-fiber/pkg/entities"
)

type Service interface {
	FetchBooks() ([]presenter.Book, error)
	FetchBookDetails(id string) (presenter.Book, error)
	AddBook(book []entities.Book) error
	EditBook(id string, book entities.Book) error
	RemoveBook(id string) error
}

type service struct {
	repository Repository
}

func NewBookService(repository Repository) Service {
	return &service{repository}
}

func (b *service) FetchBooks() ([]presenter.Book, error) {
	return b.repository.ReadBooks()
}

func (b *service) FetchBookDetails(id string) (presenter.Book, error) {
	return b.repository.ReadBookByID(id)
}

func (b *service) AddBook(book []entities.Book) error {
	return b.repository.CreateBook(book)
}

func (b *service) EditBook(id string, book entities.Book) error {
	return b.repository.UpdateBook(id, book)
}

func (b *service) RemoveBook(id string) error {
	return b.repository.DeleteBook(id)
}
