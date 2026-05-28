package service

import (
	"context"
	"errors"
	"testing"

	"demo-layered-mysql/internal/domain"
)

// Tests de Create y GetByID del ArticleService.
// Cada test documenta tres etapas:
//   Arrange → Preparar los datos y el contexto del test.
//   Act → Ejecutar la acción o método que se quiere probar.
//   Assert → Verificar que el resultado sea el esperado.

func TestCreate_ok(t *testing.T) {
	// Arrange → Preparar los datos y el contexto del test.
	ctx := context.Background()
	saved := domain.Article{
		ID:          2,
		Name:        "Lámpara de pie Nordic",
		Description: "Pantalla de lino blanco roto, trípode de madera clara y cable textil reforzado. Luz cálida regulable con pie dimmer.",
		Price:       75,
		Stock:       12,
	}
	repo := &ArticleRepositoryMock{
		CreateFunc: func(_ context.Context, name, desc string, price float64, stock int) (domain.Article, error) {
			if name != saved.Name || desc != saved.Description || price != saved.Price || stock != saved.Stock {
				t.Fatalf("repo recibió name=%q desc=%q price=%v stock=%d", name, desc, price, stock)
			}
			return saved, nil
		},
	}
	svc := NewArticleService(repo)

	// Act → Ejecutar la acción o método que se quiere probar.
	got, err := svc.Create(ctx, "  Lámpara de pie Nordic  ", "  Pantalla de lino blanco roto, trípode de madera clara y cable textil reforzado. Luz cálida regulable con pie dimmer.  ", 75, 12)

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

func TestCreate_zeroStock(t *testing.T) {
	// Arrange → Preparar los datos y el contexto del test.
	ctx := context.Background()
	saved := domain.Article{
		ID:          3,
		Name:        "Mesa auxiliar Oslo",
		Description: "Superficie redonda de roble claro y patas metálicas en negro mate.",
		Price:       89.5,
		Stock:       0,
	}
	repo := &ArticleRepositoryMock{
		CreateFunc: func(_ context.Context, name, desc string, price float64, stock int) (domain.Article, error) {
			if stock != 0 {
				t.Fatalf("repo recibió stock=%d, want 0", stock)
			}
			return saved, nil
		},
	}
	svc := NewArticleService(repo)

	// Act → Ejecutar la acción o método que se quiere probar.
	got, err := svc.Create(ctx, saved.Name, saved.Description, saved.Price, 0)

	// Assert → Verificar que el resultado sea el esperado.
	if err != nil {
		t.Fatal(err)
	}
	if got != saved {
		t.Fatalf("got %+v, want %+v", got, saved)
	}
}

func TestCreate_invalidStock(t *testing.T) {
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
	_, err := svc.Create(ctx, "Sillón modular Vega", "Módulo de tres plazas con chaise longue integrado y tapizado antimanchas.", 599, -1)

	// Assert → Verificar que el resultado sea el esperado.
	if !errors.Is(err, ErrInvalidStock) {
		t.Fatalf("err = %v", err)
	}
	if called {
		t.Fatal("no debió llamar al repositorio")
	}
}
