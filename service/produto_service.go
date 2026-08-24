package service

import (
	"context"
	"servico-de-pedidos-v3-microservicos/internal/pedidos/dominio"
)

type ProdutoRepositorio interface {
	Criar(ctx context.Context, produto dominio.Produto) (dominio.Produto, error)
	Listar(ctx context.Context) ([]dominio.Produto, error)
	BuscarPorID(ctx context.Context, id string) (dominio.Produto, error)
}

type ProdutoService struct {
	repo ProdutoRepositorio
}

func NovoProdutoService(repo ProdutoRepositorio) *ProdutoService {
	return &ProdutoService{repo: repo}
}

func (s *ProdutoService) Criar(ctx context.Context, produto dominio.Produto) (dominio.Produto, error) {
	return s.repo.Criar(ctx, produto)
}

func (s *ProdutoService) Listar(ctx context.Context) ([]dominio.Produto, error) {
	return s.repo.Listar(ctx)
}

func (s *ProdutoService) BuscarPorID(ctx context.Context, id string) (dominio.Produto, error) {
	return s.repo.BuscarPorID(ctx, id)
}
