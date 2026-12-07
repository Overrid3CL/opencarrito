package home

import "database/sql"

// Feature bundles the home dashboard handler.
type Feature struct {
	Handler *Handler
}

func New(db *sql.DB) (*Feature, error) {
	repo := NewRepository(db)
	svc := NewService(repo)
	return &Feature{Handler: NewHandler(svc)}, nil
}
