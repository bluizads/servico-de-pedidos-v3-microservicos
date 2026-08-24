package repository

import (
	"context"
	"errors"
	"fmt"
	"servico-de-pedidos-v3-microservicos/internal/pedidos/dominio"
	"servico-de-pedidos-v3-microservicos/internal/platform/database"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type ClienteRepository struct {
	pool database.DB
}

func NovoClienteRepository(pool database.DB) *ClienteRepository {
	return &ClienteRepository{pool: pool}
}

func (repo *ClienteRepository) Criar(contexto context.Context, nome, email, senhaHash string) (dominio.Cliente, error) {

	query :=
		`
		INSERT INTO clientes (name, email, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id, name, email, password_hash, created_at
		`

	var criado dominio.Cliente
	err := repo.pool.QueryRow(contexto, query, nome, email, senhaHash).Scan(&criado.ID, &criado.Name, &criado.Email, &criado.PasswordHash, &criado.CreatedAt)

	// email duplicado: banco devolve 23505
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return dominio.Cliente{}, dominio.ErrEmailJaCadastrado
	}

	if err != nil {
		return dominio.Cliente{}, fmt.Errorf("erro ao criar cliente: %w", err)
	}

	return criado, nil
}

func (repo *ClienteRepository) BuscarPorID(contexto context.Context, id string) (dominio.Cliente, error) {
	query :=
		`
		SELECT id, name, email, password_hash, created_at
		FROM clientes
		WHERE id = $1
		`

	var cliente dominio.Cliente
	err := repo.pool.QueryRow(contexto, query, id).Scan(&cliente.ID, &cliente.Name, &cliente.Email, &cliente.PasswordHash, &cliente.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return dominio.Cliente{}, dominio.ErrClienteNaoEncontrado
	}

	if err != nil {
		return dominio.Cliente{}, fmt.Errorf("erro ao buscar cliente: %w", err)
	}

	return cliente, nil
}

func (repo *ClienteRepository) Listar(contexto context.Context) ([]dominio.Cliente, error) {
	query :=
		`
		SELECT id, name, email, password_hash, created_at
		FROM clientes
		ORDER BY created_at
		`

	linhas, err := repo.pool.Query(contexto, query)
	if err != nil {
		return nil, fmt.Errorf("erros ao listar clientes: %w", err)
	}
	defer linhas.Close()

	lista := make([]dominio.Cliente, 0)

	for linhas.Next() {
		var cliente dominio.Cliente
		err := linhas.Scan(
			&cliente.ID, &cliente.Name, &cliente.Email, &cliente.PasswordHash, &cliente.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("erro ao ler cliente : %w", err)
		}

		lista = append(lista, cliente)
	}

	if linhas.Err() != nil {
		return nil, fmt.Errorf("erro ao percorrer a lista de clientes: %w", linhas.Err())
	}
	return lista, nil
}
