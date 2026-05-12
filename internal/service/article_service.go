package service

import (
	"context"
	"errors"
	"strings"

	"demo-layered-mysql/internal/domain"
	"demo-layered-mysql/internal/repository"
)

var (
	ErrInvalidName        = errors.New("name is required")
	ErrInvalidDescription = errors.New("description is required")
	ErrInvalidPrice       = errors.New("price must be greater than zero")
	ErrInvalidStock       = errors.New("stock cannot be negative")
)

// ArticleService contiene la lógica de aplicación (capa service).
type ArticleService struct {
	repo repository.ArticleRepository
}

func NewArticleService(repo repository.ArticleRepository) *ArticleService {
	return &ArticleService{repo: repo}
}

func (s *ArticleService) List(ctx context.Context) ([]domain.Article, error) {
	return s.repo.List(ctx)
}

func (s *ArticleService) Create(ctx context.Context, name, description string, price float64, stock int) (domain.Article, error) {
	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)
	if err := validateArticleFields(name, description, price, stock); err != nil {
		return domain.Article{}, err
	}
	return s.repo.Create(ctx, name, description, price, stock)
}

func (s *ArticleService) Update(ctx context.Context, id uint64, name, description string, price float64, stock int) (domain.Article, error) {
	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)
	if err := validateArticleFields(name, description, price, stock); err != nil {
		return domain.Article{}, err
	}
	return s.repo.Update(ctx, id, name, description, price, stock)
}

func (s *ArticleService) Delete(ctx context.Context, id uint64) error {
	return s.repo.Delete(ctx, id)
}

func validateArticleFields(name, description string, price float64, stock int) error {
	if name == "" {
		return ErrInvalidName
	}
	if description == "" {
		return ErrInvalidDescription
	}
	if price <= 0 {
		return ErrInvalidPrice
	}
	if stock < 0 {
		return ErrInvalidStock
	}
	return nil
}
