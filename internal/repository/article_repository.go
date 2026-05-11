package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"demo-layered-mysql/internal/domain"
)

var ErrArticleNotFound = errors.New("article not found")

// ArticleRepository define el contrato de persistencia (capa repository).
type ArticleRepository interface {
	List(ctx context.Context) ([]domain.Article, error)
	Create(ctx context.Context, name, description string, price float64, stock int) (domain.Article, error)
	Update(ctx context.Context, id uint64, name, description string, price float64, stock int) (domain.Article, error)
	Delete(ctx context.Context, id uint64) error
}

type mysqlArticleRepository struct {
	db *sql.DB
}

func NewMySQLArticleRepository(db *sql.DB) ArticleRepository {
	return &mysqlArticleRepository{db: db}
}

func (r *mysqlArticleRepository) List(ctx context.Context) ([]domain.Article, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, description, price, stock, created_at
		FROM articles ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Article
	for rows.Next() {
		var a domain.Article
		if err := rows.Scan(&a.ID, &a.Name, &a.Description, &a.Price, &a.Stock, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *mysqlArticleRepository) Create(ctx context.Context, name, description string, price float64, stock int) (domain.Article, error) {
	now := time.Now().UTC()
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO articles (name, description, price, stock, created_at) VALUES (?, ?, ?, ?, ?)`,
		name, description, price, stock, now)
	if err != nil {
		return domain.Article{}, err
	}
	lastID, err := res.LastInsertId()
	if err != nil {
		return domain.Article{}, err
	}
	return domain.Article{
		ID:          uint64(lastID),
		Name:        name,
		Description: description,
		Price:       price,
		Stock:       stock,
		CreatedAt:   now,
	}, nil
}

func (r *mysqlArticleRepository) Update(ctx context.Context, id uint64, name, description string, price float64, stock int) (domain.Article, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE articles SET name = ?, description = ?, price = ?, stock = ? WHERE id = ?`,
		name, description, price, stock, id)
	if err != nil {
		return domain.Article{}, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return domain.Article{}, err
	}
	if n == 0 {
		return domain.Article{}, ErrArticleNotFound
	}
	var createdAt time.Time
	row := r.db.QueryRowContext(ctx, `SELECT created_at FROM articles WHERE id = ?`, id)
	if err := row.Scan(&createdAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Article{}, ErrArticleNotFound
		}
		return domain.Article{}, err
	}
	return domain.Article{
		ID:          id,
		Name:        name,
		Description: description,
		Price:       price,
		Stock:       stock,
		CreatedAt:   createdAt,
	}, nil
}

func (r *mysqlArticleRepository) Delete(ctx context.Context, id uint64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM articles WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrArticleNotFound
	}
	return nil
}
