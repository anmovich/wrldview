// Package postgres privided functions for use postgres db
package postgres

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"

	"github.com/anmovich/wrldview/internal/models"
	"github.com/jackc/pgx/v5"
)

type Postgres struct {
	Conn *pgx.Conn
	ctx  context.Context
}

func New(ctx context.Context) *Postgres {
	conn, err := pgx.Connect(ctx, os.Getenv("DBURL"))
	if err != nil {
		slog.Error(err.Error())
		return nil
	}

	if err := conn.Ping(ctx); err != nil {
		panic(err)
	}

	return &Postgres{
		ctx:  ctx,
		Conn: conn,
	}
}

func NewTest() *Postgres {
	return &Postgres{}
}

func (r Postgres) NewBook(book models.Book, userID int) (int, error) {
	sqlreq := `INSERT INTO books(title, author, pages, start_time, user_id) VALUES ($1, $2, $3, $4, $5) RETURNING id;`
	var id int
	row := r.Conn.QueryRow(r.ctx, sqlreq, book.Title, book.Author, book.Pages, book.Start, strconv.Itoa(int(userID)))
	if err := row.Scan(&id); err == pgx.ErrNoRows {
		slog.Error(err.Error())
		return 0, errors.New("error while add new book")
	}
	slog.Info("succes add new book")
	return id, nil
}

func (r Postgres) CheckID(id int) error {
	sqlreq := `SELECT id FROM books WHERE id = $1`
	row := r.Conn.QueryRow(r.ctx, sqlreq, id)

	var queryID int
	err := row.Scan(&queryID)
	if err != nil {
		return err
	}

	fmt.Println(queryID)

	if queryID != id {
		return errors.New("smth wrong")
	}
	return nil
}

func (r Postgres) PatchBook(book models.UpdateBook, id int, userID int) error {
	query := `UPDATE books SET `

	counter := 1
	args := []any{}
	if book.Author != nil {
		query += fmt.Sprintf("author = $%d, ", counter)
		args = append(args, book.Author)
		counter++
	}

	if book.Title != nil {
		query += fmt.Sprintf("title = $%d, ", counter)
		args = append(args, book.Title)
		counter++
	}

	if book.Pages != nil {
		query += fmt.Sprintf("pages = $%d, ", counter)
		args = append(args, book.Pages)
		counter++
	}

	if book.Cover != nil {
		query += fmt.Sprintf("cover = $%d, ", counter)
		args = append(args, book.Cover)
		counter++
	}

	if len(args) == 0 {
		return errors.New("no any fields to update")
	}

	query = strings.TrimSuffix(query, ", ")

	query += fmt.Sprintf(" WHERE id = $%d AND user_id = $%d", counter, counter+1)

	slog.Info(query)
	args = append(args, id)
	args = append(args, strconv.Itoa(userID))
	tag, err := r.Conn.Exec(r.ctx, query, args...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("no rows find")
	}

	return nil
}

func (r Postgres) GetBook(ctx context.Context, bookID int) (*models.Book, error) {
	query := `SELECT id, title, author, pages, cover FROM public.books WHERE id=$1`
	slog.Info("book id: " + strconv.Itoa(bookID))
	var book models.Book
	if err := r.Conn.QueryRow(ctx, query, bookID).Scan(
		&book.ID,
		&book.Title,
		&book.Author,
		&book.Pages,
		&book.Cover,
	); err != nil {
		return nil, err
	}
	return &book, nil
}

func (r Postgres) DeleteBook(ctx context.Context, bookID int) error {
	query := `DELETE FROM public.books WHERE id=$1`
	_, err := r.Conn.Exec(ctx, query, bookID)
	if err != nil {
		return err
	}
	return nil
}

func (r Postgres) GETCover(bookID int) (string, error) {
	query := `SELECT cover FROM public.books WHERE id=$1`
	var cover string
	link := r.Conn.QueryRow(r.ctx, query, bookID)
	if err := link.Scan(&cover); err != nil {
		slog.Error(err.Error())
		return "", err
	}
	return cover, nil
}

func (r Postgres) DeleteCover(ctx context.Context, bookID int) error {
	query := `UPDATE books SET cover = NULL WHERE id=$1`
	if _, err := r.Conn.Exec(ctx, query, bookID); err != nil {
		slog.Error(err.Error())
		return err
	}
	return nil
}
