package service

import (
	"context"
	"errors"
	"servico-de-pedidos-v3-microservicos/model"
	"servico-de-pedidos-v3-microservicos/repository"
	"testing"
)

type pedidoRepositorioTxFake struct {
	clienteExiste     bool
	erroClienteExiste error

	pedidoInserido    model.Pedido
	erroInserirPedido error

	produtosPorID     map[string]model.Produto
	erroBuscarProduto error

	itemInserido    model.ItemPedido
	erroInserirItem error

	linhasAfetadasEstoque int64
	erroAtualizarEstoque  error

	linhasAfetadasStatus int64
	erroAtualizarStatus  error

	devolverEstoqueChamado bool
	erroDevolverEstoque    error
}

func (f *pedidoRepositorioTxFake) ClienteExiste(ctx context.Context, clienteID string) (bool, error) {
	return f.clienteExiste, f.erroClienteExiste
}

func (f *pedidoRepositorioTxFake) InserirPedido(ctx context.Context, clienteID string) (model.Pedido, error) {
	return f.pedidoInserido, f.erroInserirPedido
}

func (f *pedidoRepositorioTxFake) BuscarProduto(ctx context.Context, produtoID string) (model.Produto, error) {
	if f.erroBuscarProduto != nil {
		return model.Produto{}, f.erroBuscarProduto
	}
	return f.produtosPorID[produtoID], nil
}

func (f *pedidoRepositorioTxFake) InserirItem(ctx context.Context, pedidoID, produtoID string, precoNaCompra float64, quantidade int) (model.ItemPedido, error) {
	return f.itemInserido, f.erroInserirItem
}

func (f *pedidoRepositorioTxFake) AtualizarEstoqueComChecagem(ctx context.Context, produtoID string, quantidade int) (int64, error) {
	return f.linhasAfetadasEstoque, f.erroAtualizarEstoque
}

func (f *pedidoRepositorioTxFake) DevolverEstoque(ctx context.Context, produtoID string, quantidade int) error {
	f.devolverEstoqueChamado = true
	return f.erroDevolverEstoque
}

type pedidoRepoFake struct {
	tx *pedidoRepositorioTxFake

	pedidoParaDevolver model.Pedido
	erroBuscarPorID    error

	linhasAfetadasStatus int64
	erroAtualizarStatus  error
}

func (f *pedidoRepoFake) ExecutarEmTransacao(ctx context.Context, fn func(tx repository.PedidoRepositorioTransacao) error) error {
	return fn(f.tx)
}

func (f *pedidoRepoFake) BuscarPorID(ctx context.Context, id string) (model.Pedido, error) {
	return f.pedidoParaDevolver, f.erroBuscarPorID
}
func (f *pedidoRepoFake) Listar(ctx context.Context, limit, offset int) ([]model.Pedido, error) {
	return nil, nil
}

func (f *pedidoRepositorioTxFake) AtualizarStatusCondicional(ctx context.Context, id string, statusAtual, statusNovo model.StatusPedido) (int64, error) {
	return f.linhasAfetadasStatus, f.erroAtualizarStatus
}

func (f *pedidoRepoFake) AtualizarStatusCondicional(ctx context.Context, id string, statusAtual, statusNovo model.StatusPedido) (int64, error) {
	return f.linhasAfetadasStatus, f.erroAtualizarStatus
}

func TestPedidoServiceCriar_Sucesso(t *testing.T) {
	tx := &pedidoRepositorioTxFake{
		clienteExiste:  true,
		pedidoInserido: model.Pedido{ID: "1", ClienteID: "c1"},
		produtosPorID: map[string]model.Produto{
			"prod1": {ID: "prod1", Nome: "mouse", Preco: 99.99},
		},
		itemInserido:          model.ItemPedido{ID: "item1", Quantidade: 2},
		linhasAfetadasEstoque: 1,
	}
	repo := &pedidoRepoFake{tx: tx}
	s := NovoPedidoService(repo)

	pedido, err := s.Criar(context.Background(), model.CriarPedidoRequest{
		ClienteID: "c1",
		Itens: []model.ItemPedidoRequest{
			{ProdutoID: "prod1", Quantidade: 2},
		},
	})

	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if pedido.ID != "1" {
		t.Errorf("pedido.ID = %q, wanted: %q", pedido.ID, "1")
	}
	if len(pedido.Itens) != 1 {
		t.Fatalf("len(pedido.Itens) = %d, wanted: 1", len(pedido.Itens))
	}
}

func TestPedidoServiceCriar_ClienteNaoEncontrado(t *testing.T) {
	tx := &pedidoRepositorioTxFake{
		clienteExiste: false,
	}
	repo := &pedidoRepoFake{tx: tx}
	s := NovoPedidoService(repo)

	_, err := s.Criar(context.Background(), model.CriarPedidoRequest{
		ClienteID: "c1",
		Itens: []model.ItemPedidoRequest{
			{ProdutoID: "prod1", Quantidade: 2},
		},
	})

	if !errors.Is(err, model.ErrClienteNaoEncontrado) {
		t.Errorf("err = %v, wanted: %v", err, model.ErrClienteNaoEncontrado)
	}
}

func TestPedidoServiceCriar_QuantidadeInvalida(t *testing.T) {
	tx := &pedidoRepositorioTxFake{
		clienteExiste: true,
	}
	repo := &pedidoRepoFake{tx: tx}
	s := NovoPedidoService(repo)

	_, err := s.Criar(context.Background(), model.CriarPedidoRequest{
		ClienteID: "c1",
		Itens: []model.ItemPedidoRequest{
			{ProdutoID: "prod1", Quantidade: 0},
		},
	})

	if !errors.Is(err, model.ErrQuantidadeInvalida) {
		t.Errorf("err = %v, wanted: %v", err, model.ErrQuantidadeInvalida)
	}
}

func TestPedidoServiceCriar_ProdutoNaoEncontrado(t *testing.T) {
	tx := &pedidoRepositorioTxFake{
		clienteExiste:     true,
		erroBuscarProduto: model.ErrProdutoNaoEncontrado,
	}
	repo := &pedidoRepoFake{tx: tx}
	s := NovoPedidoService(repo)

	_, err := s.Criar(context.Background(), model.CriarPedidoRequest{
		ClienteID: "c1",
		Itens: []model.ItemPedidoRequest{
			{ProdutoID: "prod1", Quantidade: 2},
		},
	})

	if !errors.Is(err, model.ErrProdutoNaoEncontrado) {
		t.Errorf("err = %v, wanted: %v", err, model.ErrProdutoNaoEncontrado)
	}
}

func TestPedidoServiceCriar_EstoqueInsuficiente(t *testing.T) {
	tx := &pedidoRepositorioTxFake{
		clienteExiste:  true,
		pedidoInserido: model.Pedido{ID: "1", ClienteID: "c1"},
		produtosPorID: map[string]model.Produto{
			"prod1": {ID: "prod1", Nome: "mouse", Preco: 99.99},
		},
		itemInserido:          model.ItemPedido{ID: "item1", Quantidade: 2},
		linhasAfetadasEstoque: 0,
	}
	repo := &pedidoRepoFake{tx: tx}
	s := NovoPedidoService(repo)

	_, err := s.Criar(context.Background(), model.CriarPedidoRequest{
		ClienteID: "c1",
		Itens: []model.ItemPedidoRequest{
			{ProdutoID: "prod1", Quantidade: 3},
		},
	})

	if !errors.Is(err, model.ErrEstoqueInsuficiente) {
		t.Errorf("err = %v, wanted: %v", err, model.ErrEstoqueInsuficiente)
	}
}

func TestPedidoServicePagar_Sucesso(t *testing.T) {
	repo := &pedidoRepoFake{
		pedidoParaDevolver:   model.Pedido{ID: "1", Status: model.StatusPendente},
		linhasAfetadasStatus: 1,
	}
	s := NovoPedidoService(repo)

	pedido, err := s.Pagar(context.Background(), "1")

	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if pedido.Status != model.StatusPago {
		t.Errorf("pedido.Status = %v, wanted: %v", pedido.Status, model.StatusPago)
	}
}

func TestPedidoServicePagar_StatusInsuficiente(t *testing.T) {
	repo := &pedidoRepoFake{
		pedidoParaDevolver:   model.Pedido{ID: "1", Status: model.StatusPendente},
		linhasAfetadasStatus: 0,
	}
	s := NovoPedidoService(repo)

	_, err := s.Pagar(context.Background(), "1")

	if !errors.Is(err, model.ErrMudancasStatusInvalida) {
		t.Errorf("err = %v, wanted: %v", err, model.ErrMudancasStatusInvalida)
	}
}

func TestPedidoServiceCancelar_Sucesso(t *testing.T) {
	repo := &pedidoRepoFake{
		pedidoParaDevolver: model.Pedido{
			ID:    "1",
			Itens: []model.ItemPedido{{ProdutoID: "prod1", Quantidade: 2}},
		},
		tx: &pedidoRepositorioTxFake{
			linhasAfetadasStatus: 1,
		},
	}

	s := NovoPedidoService(repo)

	pedido, err := s.Cancelar(context.Background(), "1")
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	if pedido.Status != model.StatusCancelado {
		t.Errorf("pedido.Status = %v, wanted: %v", err, model.ErrMudancasStatusInvalida)
	}
}

func TestPedidoServiceCancelar_StatusInvalido(t *testing.T) {
	tx := &pedidoRepositorioTxFake{
		linhasAfetadasStatus: 0,
	}

	repo := &pedidoRepoFake{
		pedidoParaDevolver: model.Pedido{
			ID:    "1",
			Itens: []model.ItemPedido{{ProdutoID: "prod1", Quantidade: 2}},
		},
		tx: tx,
	}

	s := NovoPedidoService(repo)

	_, err := s.Cancelar(context.Background(), "1")

	if !errors.Is(err, model.ErrMudancasStatusInvalida) {
		t.Errorf("err = %v, wanted: %v", err, model.ErrMudancasStatusInvalida)
	}
	if tx.devolverEstoqueChamado {
		t.Error("DevolverEstoque foi chamado mesmo com a atualizacao de status falhando")
	}
}
