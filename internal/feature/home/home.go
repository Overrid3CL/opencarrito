package home

import "database/sql"

// Feature bundles the home dashboard handler.
type Feature struct {
	Handler *Handler
}

func New(_ *sql.DB) (*Feature, error) {
	return &Feature{Handler: NewHandler(NewService())}, nil
}
