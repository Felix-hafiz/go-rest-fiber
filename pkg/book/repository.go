package book

import (
	"github.com/Felix-hafiz/go-rest-fiber/api/presenter"
	"github.com/Felix-hafiz/go-rest-fiber/pkg/entities"
	"gorm.io/gorm"
)

type Repository interface {
	ReadBooks() ([]presenter.Book, error)
	ReadBookByID(id string) (presenter.Book, error)
	CreateBook(book []entities.Book) error
	UpdateBook(id string, book entities.Book) error
	DeleteBook(id string) error
}

type repository struct {
	db *gorm.DB
}

func NewBookRepository(db *gorm.DB) Repository {
	return &repository{db}
}

func (b *repository) ReadBooks() ([]presenter.Book, error) {
	var books []presenter.Book

	result := b.db.Model(&entities.Book{}).Find(&books)
	if result.Error != nil {
		return nil, result.Error
	}

	return books, nil
}

func (b *repository) ReadBookByID(id string) (presenter.Book, error) {
	var book presenter.Book

	result := b.db.Model(&entities.Book{}).First(&book, "id = ?", id)
	if result.Error != nil {
		return presenter.Book{}, result.Error
	}

	return book, nil
}

func (b *repository) CreateBook(book []entities.Book) error {
	result := b.db.Create(&book)
	return result.Error
}

func (b *repository) UpdateBook(id string, book entities.Book) error {
	result := b.db.Model(&entities.Book{}).Where("id = ?", id).Updates(book)
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return result.Error
}

func (b *repository) DeleteBook(id string) error {
	result := b.db.Delete(&entities.Book{}, "id = ?", id)
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return result.Error
}
