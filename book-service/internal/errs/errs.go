// Package errs provided all errors on project
package errs

import "errors"

var (
	ErrBookWrongPages  = errors.New("pages cant be smaller or equal 0")
	ErrBookWrongTitle  = errors.New("title cant be null")
	ErrBookWrongAuthor = errors.New("author cant be null")
	ErrBookWrongID     = errors.New("iD cant be <= 0")

	ErrNoID       = errors.New("no id in base")
	ErrNoRowsFind = errors.New("no rows find")

	ErrNoCover = errors.New("no cover find")
)
