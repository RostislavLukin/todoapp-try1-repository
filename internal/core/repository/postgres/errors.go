package repositorypostgres

import (
	"errors"
)

var (
	ErrNoRows             = errors.New("no row")
	ErrViolatesForeignKey = errors.New("violates foreign key")
	ErrUnknown            = errors.New("unknown")
)
