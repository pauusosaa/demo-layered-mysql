package service

import (
	"context"
	"errors"

	"demo-layered-mysql/internal/domain"
	"demo-layered-mysql/internal/repository"
)

var _ repository.ArticleRepository = (*ArticleRepositoryMock)(nil)

// ArticleRepositoryMock implementa repository.ArticleRepository solo para tests.
// Configurá con funciones los métodos que use cada test; el resto devuelve error.
type ArticleRepositoryMock struct {
	GetByIDFunc func(ctx context.Context, id uint64) (domain.Article, error)
	CreateFunc  func(ctx context.Context, name, description string, price float64, stock int) (domain.Article, error)
}

func (m *ArticleRepositoryMock) List(context.Context) ([]domain.Article, error) {
	return nil, errors.New("mock: List no usado en este test")
}

func (m *ArticleRepositoryMock) GetByID(ctx context.Context, id uint64) (domain.Article, error) {
	if m.GetByIDFunc == nil {
		return domain.Article{}, errors.New("mock: GetByIDFunc no configurada")
	}
	return m.GetByIDFunc(ctx, id)
}

func (m *ArticleRepositoryMock) Create(ctx context.Context, name, description string, price float64, stock int) (domain.Article, error) {
	if m.CreateFunc == nil {
		return domain.Article{}, errors.New("mock: CreateFunc no configurada")
	}
	return m.CreateFunc(ctx, name, description, price, stock)
}

func (m *ArticleRepositoryMock) Update(context.Context, uint64, string, string, float64, int) (domain.Article, error) {
	return domain.Article{}, errors.New("mock: Update no usado en este test")
}

func (m *ArticleRepositoryMock) Delete(context.Context, uint64) error {
	return errors.New("mock: Delete no usado en este test")
}
