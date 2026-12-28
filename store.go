package main

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound is returned when a list or item does not exist.
var ErrNotFound = errors.New("not found")

// Store is the contract the handlers depend on, like a repository interface.
// The real Postgres store and the fake test store both implement it.
type Store interface {
	AllLists(ctx context.Context) ([]List, error)
	CreateList(ctx context.Context, l List) (List, error)
	DeleteList(ctx context.Context, id int64) error
	ItemsInList(ctx context.Context, listID int64) ([]Item, error)
	CreateItem(ctx context.Context, item Item) (Item, error)
	DeleteItem(ctx context.Context, id int64) error
}

// PostgresStore implements Store using a Postgres connection pool.
type PostgresStore struct {
	db *pgxpool.Pool
}

func NewPostgresStore(db *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{db: db}
}

// AllLists returns every list, newest first.
func (s *PostgresStore) AllLists(ctx context.Context) ([]List, error) {
	rows, err := s.db.Query(ctx,
		`SELECT id, name, notes, created_at FROM lists ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[List])
}

// CreateList creates a new list
func (s *PostgresStore) CreateList(ctx context.Context, l List) (List, error) {
	err := s.db.QueryRow(ctx,
		`INSERT INTO lists (name, notes, created_at) VALUES ($1, $2, $3) RETURNING id`,
		l.Name, l.Notes, l.CreatedAt).Scan(&l.ID)
	return l, err
}

// DeleteList deletes a list from its id.
func (s *PostgresStore) DeleteList(ctx context.Context, id int64) error {
	tag, err := s.db.Exec(ctx, `DELETE FROM lists WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ItemsInList returns all items from a specific list from its id.
func (s *PostgresStore) ItemsInList(ctx context.Context, listID int64) ([]Item, error) {
	rows, err := s.db.Query(ctx,
		`SELECT id, list_id, name, notes, created_at
		 FROM items WHERE list_id = $1 ORDER BY created_at DESC`, listID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Item])
}

// CreateItem adds an item to a list.
func (s *PostgresStore) CreateItem(ctx context.Context, item Item) (Item, error) {
	err := s.db.QueryRow(ctx,
		`INSERT INTO items (list_id, name, notes, created_at)
		 VALUES ($1, $2, $3, $4) RETURNING id`,
		item.ListID, item.Name, item.Notes, item.CreatedAt).Scan(&item.ID)
	return item, err
}

// DeleteItem deletes an item from a specific list based on its id.
func (s *PostgresStore) DeleteItem(ctx context.Context, id int64) error {
	tag, err := s.db.Exec(ctx, `DELETE FROM items WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
