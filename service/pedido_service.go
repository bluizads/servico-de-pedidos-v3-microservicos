package service

import (
	"context"
	"servico-de-pedidos-v3-microservicos/internal/pedidos/dominio"
	"servico-de-pedidos-v3-microservicos/repository"
)

type PedidoRepositorio interface {
	BuscarPorID(ctx context.Context, id string) (dominio.Pedido, error)
	Listar(ctx context.Context, limit, offset int) ([]dominio.Pedido, error)
	ExecutarEmTransacao(ctx context.Context, fn func(tx repository.PedidoRepositorioTransacao) error) error
	AtualizarStatusCondicional(ctx context.Context, id string, statusAtual, statusNovo dominio.StatusPedido) (int64, error)
}

type PedidoService struct {
	repo PedidoRepositorio
}

func NovoPedidoService(repo PedidoRepositorio) *PedidoService {
	return &PedidoService{repo: repo}
}

func (s *PedidoService) Criar(ctx context.Context, req dominio.CriarPedidoRequest) (dominio.Pedido, error) {
	var pedido dominio.Pedido

	err := s.repo.ExecutarEmTransacao(ctx, func(tx repository.PedidoRepositorioTransacao) error {
		clienteExiste, err := tx.ClienteExiste(ctx, req.ClienteID)
		if err != nil {
			return err
		}
		if !clienteExiste {
			return dominio.ErrClienteNaoEncontrado
		}

		pedido, err = tx.InserirPedido(ctx, req.ClienteID)
		if err != nil {
			return err
		}

		for _, itemReq := range req.Itens {
			if itemReq.Quantidade <= 0 {
				return dominio.ErrQuantidadeInvalida
			}

			produto, err := tx.BuscarProduto(ctx, itemReq.ProdutoID)
			if err != nil {
				return err
			}

			item, err := tx.InserirItem(ctx, pedido.ID, produto.ID, produto.Preco, itemReq.Quantidade)
			if err != nil {
				return err
			}

			linhasAfetadas, err := tx.AtualizarEstoqueComChecagem(ctx, produto.ID, itemReq.Quantidade)
			if err != nil {
				return err
			}
			if linhasAfetadas == 0 {
				return dominio.ErrEstoqueInsuficiente
			}

			pedido.Itens = append(pedido.Itens, item)
		}

		return nil
	})

	if err != nil {
		return dominio.Pedido{}, err
	}

	return pedido, nil
}

func (s *PedidoService) Listar(ctx context.Context, limit, offset int) ([]dominio.Pedido, error) {
	return s.repo.Listar(ctx, limit, offset)
}

func (s *PedidoService) BuscarPorID(ctx context.Context, id string) (dominio.Pedido, error) {
	return s.repo.BuscarPorID(ctx, id)
}

func (s *PedidoService) Pagar(ctx context.Context, id string) (dominio.Pedido, error) {
	pedido, err := s.repo.BuscarPorID(ctx, id)
	if err != nil {
		return dominio.Pedido{}, err
	}

	linhasAfetadas, err := s.repo.AtualizarStatusCondicional(ctx, id, dominio.StatusPendente, dominio.StatusPago)
	if err != nil {
		return dominio.Pedido{}, err
	}
	if linhasAfetadas == 0 {
		return dominio.Pedido{}, dominio.ErrMudancasStatusInvalida
	}

	pedido.Status = dominio.StatusPago
	return pedido, nil
}

func (s *PedidoService) Cancelar(ctx context.Context, id string) (dominio.Pedido, error) {
	pedido, err := s.repo.BuscarPorID(ctx, id)
	if err != nil {
		return dominio.Pedido{}, err
	}

	err = s.repo.ExecutarEmTransacao(ctx, func(tx repository.PedidoRepositorioTransacao) error {
		linhasAfetadas, err := tx.AtualizarStatusCondicional(ctx, id, dominio.StatusPendente, dominio.StatusCancelado)
		if err != nil {
			return err
		}
		if linhasAfetadas == 0 {
			return dominio.ErrMudancasStatusInvalida
		}

		for _, item := range pedido.Itens {
			if err := tx.DevolverEstoque(ctx, item.ProdutoID, item.Quantidade); err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return dominio.Pedido{}, err
	}

	pedido.Status = dominio.StatusCancelado
	return pedido, nil
}
