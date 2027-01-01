// Package repository provided interfaces for db
package repository

import (
	"context"

	"github.com/anmovich/wrldview/internal/models"
)

type Book interface {
	NewBook(book models.Book, userID int) (int, error)
	CheckID(id int) error
	PatchBook(book models.UpdateBook, id int, userID int) error
	GetBook(ctx context.Context, bookID int) (*models.Book, error)
	DeleteBook(ctx context.Context, bookID int) error
}

type Cover interface {
	GETCover(bookID int) (string, error)
	DeleteCover(ctx context.Context, bookID int) error
}

type Repository interface {
	Book
	Cover
}
