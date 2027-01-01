// Package service for internal logic
package service

import (
	"context"
	"errors"
	"log/slog"
	"strconv"

	"github.com/anmovich/wrldview/internal/errs"
	"github.com/anmovich/wrldview/internal/models"
	grpcpb "github.com/anmovich/wrldview/internal/transport/grpc"
	"github.com/anmovich/wrldview/internal/validator"
)

func (s Service) NewBook(book models.Book, token string) (int, error) {
	credentials, err := s.rpc.Client.Validate(context.Background(), &grpcpb.AuthValidateRequest{
		Token: token,
	})
	if err != nil {
		return 0, err
	}
	slog.Info("SERVICE ID" + strconv.Itoa(int(credentials.Id)))
	id, err := s.Repo.NewBook(book, int(credentials.Id))
	if err != nil {
		slog.Error(err.Error())
		return 0, errors.New("error while add new book")
	}
	return id, nil
}

func (s Service) PatchBook(book models.UpdateBook, id int, userID int) error {
	err := validator.IdValidate(id)
	if err != nil {
		slog.Error(err.Error())
		return err
	}
	err = s.Repo.CheckID(id)
	if err != nil {
		slog.Error(err.Error())
		return errs.ErrNoID
	}

	err = s.Repo.PatchBook(book, id, userID)
	if err != nil {
		slog.Error(err.Error())
		return errs.ErrNoRowsFind
	}
	return nil
}

func (s Service) GetBook(bookId int) (*models.Book, error) {
	book, err := s.Repo.GetBook(context.Background(), bookId)
	if err != nil {
		slog.Error(err.Error())
		return nil, err
	}
	return book, nil
}

func (s Service) DeleteBook(bookId int) error {
	if err := s.DeleteCover(bookId); err != nil {
		return err
	}
	if err := s.Repo.DeleteBook(context.Background(), bookId); err != nil {
		slog.Error(err.Error())
	}
	return nil
}
