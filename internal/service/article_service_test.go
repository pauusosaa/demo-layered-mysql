package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"demo-layered-mysql/internal/domain"
	"demo-layered-mysql/internal/repository"
)

// Tests de Create y GetByID del ArticleService.
// Cada test documenta tres etapas:
//   Arrange → Preparar los datos y el contexto del test.
//   Act → Ejecutar la acción o método que se quiere probar.
//   Assert → Verificar que el resultado sea el esperado.

func TestGetByID_ok(t *testing.T) {
	// Arrange → Preparar los datos y el contexto del test.
	ctx := context.Background()
	want := domain.Article{
		ID:          1,
		Name:        "Mesa de comedor Helga",
		Description: "Tablero rectangular de roble envejecido, patas de metal negro mate y cantos redondeados. Superficie lisa al tacto; ideal para seis comensales.",
		Price:       429.99,
		Stock:       12,
		CreatedAt:   time.Unix(1, 0).UTC(),
	}
	repo := &ArticleRepositoryMock{
		GetByIDFunc: func(_ context.Context, id uint64) (domain.Article, error) {
			if id != 1 {
				t.Fatalf("id = %d", id)
			}
			return want, nil
		},
	}
	svc := NewArticleService(repo)

	// Act → Ejecutar la acción o método que se quiere probar.
	got, err := svc.GetByID(ctx, 1)

	// Assert → Verificar que el resultado sea el esperado.
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestGetByID_notFound(t *testing.T) {
	// Arrange → Preparar los datos y el contexto del test.
	ctx := context.Background()
	repo := &ArticleRepositoryMock{
		GetByIDFunc: func(context.Context, uint64) (domain.Article, error) {
			return domain.Article{}, repository.ErrArticleNotFound
		},
	}
	svc := NewArticleService(repo)

	// Act → Ejecutar la acción o método que se quiere probar.
	_, err := svc.GetByID(ctx, 99)

	// Assert → Verificar que el resultado sea el esperado.
	if !errors.Is(err, repository.ErrArticleNotFound) {
		t.Fatalf("err = %v", err)
	}
}

func TestCreate_ok(t *testing.T) {
	// Arrange → Preparar los datos y el contexto del test.
	ctx := context.Background()
	saved := domain.Article{
		ID:          2,
		Name:        "Lámpara de pie Nordic",
		Description: "Pantalla de lino blanco roto, trípode de madera clara y cable textil reforzado. Luz cálida regulable con pie dimmer.",
		Price:       75,
		Stock:       8,
	}
	repo := &ArticleRepositoryMock{
		CreateFunc: func(_ context.Context, name, desc string, price float64, stock int) (domain.Article, error) {
			if name != saved.Name || desc != saved.Description || price != saved.Price || stock != saved.Stock {
				t.Fatalf("repo recibió name=%q desc=%q price=%v stock=%v", name, desc, price, stock)
			}
			return saved, nil
		},
	}
	svc := NewArticleService(repo)

	// Act → Ejecutar la acción o método que se quiere probar.
	got, err := svc.Create(ctx, "  Lámpara de pie Nordic  ", "  Pantalla de lino blanco roto, trípode de madera clara y cable textil reforzado. Luz cálida regulable con pie dimmer.  ", 75, 8)

	// Assert → Verificar que el resultado sea el esperado.
	if err != nil {
		t.Fatal(err)
	}
	if got != saved {
		t.Fatalf("got %+v, want %+v", got, saved)
	}
}

func TestCreate_invalidName(t *testing.T) {
	// Arrange → Preparar los datos y el contexto del test.
	ctx := context.Background()
	called := false
	repo := &ArticleRepositoryMock{
		CreateFunc: func(context.Context, string, string, float64, int) (domain.Article, error) {
			called = true
			return domain.Article{}, nil
		},
	}
	svc := NewArticleService(repo)

	// Act → Ejecutar la acción o método que se quiere probar.
	_, err := svc.Create(ctx, "   ", "Respaldo alto con costuras verticales y tapizado gris perla.", 1, 0)

	// Assert → Verificar que el resultado sea el esperado.
	if !errors.Is(err, ErrInvalidName) {
		t.Fatalf("err = %v", err)
	}
	if called {
		t.Fatal("no debió llamar al repositorio")
	}
}
