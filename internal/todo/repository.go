package todo

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	GetAll(ctx context.Context) ([]Todo, error)
	GetByID(ctx context.Context, id int) (*Todo, error)
	Create(ctx context.Context, title, description string) (*Todo, error)
	Update(ctx context.Context, id int, fields UpdateFields) (*Todo, error)
	Delete(ctx context.Context, id int) error
}

type repo struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &repo{db: db}
}

const todoColumns = `id, title, COALESCE(description, ''), is_done, created_at, updated_at`

func scanTodo(row pgx.Row) (*Todo, error) {
	var t Todo
	if err := row.Scan(&t.ID, &t.Title, &t.Description, &t.IsDone, &t.CreatedAt, &t.UpdatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &t, nil
}

func (r *repo) GetAll(ctx context.Context) ([]Todo, error) {
	rows, err := r.db.Query(ctx, `SELECT `+todoColumns+` FROM todos ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]Todo, 0)
	for rows.Next() {
		t, err := scanTodo(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *t)
	}
	return list, rows.Err()
}

func (r *repo) GetByID(ctx context.Context, id int) (*Todo, error) {
	return scanTodo(r.db.QueryRow(ctx, `SELECT `+todoColumns+` FROM todos WHERE id = $1`, id))
}

func (r *repo) Create(ctx context.Context, title, description string) (*Todo, error) {
	return scanTodo(r.db.QueryRow(ctx,
		`INSERT INTO todos (title, description) VALUES ($1, $2) RETURNING `+todoColumns,
		title, description))
}

func (r *repo) Update(ctx context.Context, id int, fields UpdateFields) (*Todo, error) {
	return scanTodo(r.db.QueryRow(ctx, `UPDATE todos
        SET title = COALESCE($1, title), description = COALESCE($2, description),
            is_done = COALESCE($3, is_done), updated_at = NOW()
        WHERE id = $4 RETURNING `+todoColumns,
		fields.Title, fields.Description, fields.IsDone, id))
}

func (r *repo) Delete(ctx context.Context, id int) error {
	_, err := r.db.Exec(ctx, `DELETE FROM todos WHERE id = $1`, id)
	return err
}
