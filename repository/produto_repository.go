package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"servico-de-pedidos-v3-microservicos/internal/pedidos/dominio"
	"servico-de-pedidos-v3-microservicos/internal/platform/database"
)

type ProdutoRepository struct {
	pool database.DB
}

func NovoProdutoRepository(pool database.DB) *ProdutoRepository {
	return &ProdutoRepository{pool: pool}
}

func (repo *ProdutoRepository) Criar(contexto context.Context, produto dominio.Produto) (dominio.Produto, error) {
	query :=
		`
		INSERT INTO produtos (nome, preco, estoque)
		VALUES ($1, $2, $3)
		RETURNING id, nome, preco, estoque, created_at
		`

	var criado dominio.Produto
	err := repo.pool.QueryRow(contexto, query, produto.Nome, produto.Preco, produto.Estoque).Scan(&criado.ID, &criado.Nome, &criado.Preco, &criado.Estoque, &criado.CreatedAt)

	if err != nil {
		return dominio.Produto{}, fmt.Errorf("erro ao criar produto: %w", err)
	}

	return criado, nil
}

func (repo *ProdutoRepository) BuscarPorID(contexto context.Context, id string) (dominio.Produto, error) {
	query :=
		`
		SELECT id, nome, preco, estoque, created_at
		FROM produtos
		WHERE id = $1
		`

	var produto dominio.Produto
	err := repo.pool.QueryRow(contexto, query, id).Scan(&produto.ID, &produto.Nome, &produto.Preco, &produto.Estoque, &produto.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return dominio.Produto{}, dominio.ErrProdutoNaoEncontrado
	}

	if err != nil {
		return dominio.Produto{}, fmt.Errorf("erro ao buscar produto: %w", err)
	}

	return produto, nil
}

func (repo *ProdutoRepository) Listar(contexto context.Context) ([]dominio.Produto, error) {
	query :=
		`
		SELECT id, nome, preco, estoque, created_at
		FROM produtos
		ORDER BY created_at
		`

	linhas, err := repo.pool.Query(contexto, query)
	if err != nil {
		return nil, fmt.Errorf("erros ao listar produtos: %w", err)
	}
	defer linhas.Close()

	lista := make([]dominio.Produto, 0)

	for linhas.Next() {
		var produto dominio.Produto
		err := linhas.Scan(
			&produto.ID, &produto.Nome, &produto.Preco, &produto.Estoque, &produto.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("erro ao ler produto: %w", err)
		}

		lista = append(lista, produto)
	}

	if linhas.Err() != nil {
		return nil, fmt.Errorf("erro ao percorrer a lista de produtos: %w", linhas.Err())
	}
	return lista, nil
}
