package service

import (
	"context"
	"errors"
	"servico-de-pedidos-v3-microservicos/internal/pedidos/dominio"
	"servico-de-pedidos-v3-microservicos/repository"
	"testing"
)

type pedidoRepositorioTxFake struct {
	clienteExiste     bool
	erroClienteExiste error

	pedidoInserido    dominio.Pedido
	erroInserirPedido error

	produtosPorID     map[string]dominio.Produto
	erroBuscarProduto error

	itemInserido    dominio.ItemPedido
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

func (f *pedidoRepositorioTxFake) InserirPedido(ctx context.Context, clienteID string) (dominio.Pedido, error) {
	return f.pedidoInserido, f.erroInserirPedido
}

func (f *pedidoRepositorioTxFake) BuscarProduto(ctx context.Context, produtoID string) (dominio.Produto, error) {
	if f.erroBuscarProduto != nil {
		return dominio.Produto{}, f.erroBuscarProduto
	}
	return f.produtosPorID[produtoID], nil
}

func (f *pedidoRepositorioTxFake) InserirItem(ctx context.Context, pedidoID, produtoID string, precoNaCompra float64, quantidade int) (dominio.ItemPedido, error) {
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

	pedidoParaDevolver dominio.Pedido
	erroBuscarPorID    error

	linhasAfetadasStatus int64
	erroAtualizarStatus  error
}

func (f *pedidoRepoFake) ExecutarEmTransacao(ctx context.Context, fn func(tx repository.PedidoRepositorioTransacao) error) error {
	return fn(f.tx)
}

func (f *pedidoRepoFake) BuscarPorID(ctx context.Context, id string) (dominio.Pedido, error) {
	return f.pedidoParaDevolver, f.erroBuscarPorID
}
func (f *pedidoRepoFake) Listar(ctx context.Context, limit, offset int) ([]dominio.Pedido, error) {
	return nil, nil
}

func (f *pedidoRepositorioTxFake) AtualizarStatusCondicional(ctx context.Context, id string, statusAtual, statusNovo dominio.StatusPedido) (int64, error) {
	return f.linhasAfetadasStatus, f.erroAtualizarStatus
}

func (f *pedidoRepoFake) AtualizarStatusCondicional(ctx context.Context, id string, statusAtual, statusNovo dominio.StatusPedido) (int64, error) {
	return f.linhasAfetadasStatus, f.erroAtualizarStatus
}

func TestPedidoServiceCriar_Sucesso(t *testing.T) {
	tx := &pedidoRepositorioTxFake{
		clienteExiste:  true,
		pedidoInserido: dominio.Pedido{ID: "1", ClienteID: "c1"},
		produtosPorID: map[string]dominio.Produto{
			"prod1": {ID: "prod1", Nome: "mouse", Preco: 99.99},
		},
		itemInserido:          dominio.ItemPedido{ID: "item1", Quantidade: 2},
		linhasAfetadasEstoque: 1,
	}
	repo := &pedidoRepoFake{tx: tx}
	s := NovoPedidoService(repo)

	pedido, err := s.Criar(context.Background(), dominio.CriarPedidoRequest{
		ClienteID: "c1",
		Itens: []dominio.ItemPedidoRequest{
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

	_, err := s.Criar(context.Background(), dominio.CriarPedidoRequest{
		ClienteID: "c1",
		Itens: []dominio.ItemPedidoRequest{
			{ProdutoID: "prod1", Quantidade: 2},
		},
	})

	if !errors.Is(err, dominio.ErrClienteNaoEncontrado) {
		t.Errorf("err = %v, wanted: %v", err, dominio.ErrClienteNaoEncontrado)
	}
}

func TestPedidoServiceCriar_QuantidadeInvalida(t *testing.T) {
	tx := &pedidoRepositorioTxFake{
		clienteExiste: true,
	}
	repo := &pedidoRepoFake{tx: tx}
	s := NovoPedidoService(repo)

	_, err := s.Criar(context.Background(), dominio.CriarPedidoRequest{
		ClienteID: "c1",
		Itens: []dominio.ItemPedidoRequest{
			{ProdutoID: "prod1", Quantidade: 0},
		},
	})

	if !errors.Is(err, dominio.ErrQuantidadeInvalida) {
		t.Errorf("err = %v, wanted: %v", err, dominio.ErrQuantidadeInvalida)
	}
}

func TestPedidoServiceCriar_ProdutoNaoEncontrado(t *testing.T) {
	tx := &pedidoRepositorioTxFake{
		clienteExiste:     true,
		erroBuscarProduto: dominio.ErrProdutoNaoEncontrado,
	}
	repo := &pedidoRepoFake{tx: tx}
	s := NovoPedidoService(repo)

	_, err := s.Criar(context.Background(), dominio.CriarPedidoRequest{
		ClienteID: "c1",
		Itens: []dominio.ItemPedidoRequest{
			{ProdutoID: "prod1", Quantidade: 2},
		},
	})

	if !errors.Is(err, dominio.ErrProdutoNaoEncontrado) {
		t.Errorf("err = %v, wanted: %v", err, dominio.ErrProdutoNaoEncontrado)
	}
}

func TestPedidoServiceCriar_EstoqueInsuficiente(t *testing.T) {
	tx := &pedidoRepositorioTxFake{
		clienteExiste:  true,
		pedidoInserido: dominio.Pedido{ID: "1", ClienteID: "c1"},
		produtosPorID: map[string]dominio.Produto{
			"prod1": {ID: "prod1", Nome: "mouse", Preco: 99.99},
		},
		itemInserido:          dominio.ItemPedido{ID: "item1", Quantidade: 2},
		linhasAfetadasEstoque: 0,
	}
	repo := &pedidoRepoFake{tx: tx}
	s := NovoPedidoService(repo)

	_, err := s.Criar(context.Background(), dominio.CriarPedidoRequest{
		ClienteID: "c1",
		Itens: []dominio.ItemPedidoRequest{
			{ProdutoID: "prod1", Quantidade: 3},
		},
	})

	if !errors.Is(err, dominio.ErrEstoqueInsuficiente) {
		t.Errorf("err = %v, wanted: %v", err, dominio.ErrEstoqueInsuficiente)
	}
}

func TestPedidoServicePagar_Sucesso(t *testing.T) {
	repo := &pedidoRepoFake{
		pedidoParaDevolver:   dominio.Pedido{ID: "1", Status: dominio.StatusPendente},
		linhasAfetadasStatus: 1,
	}
	s := NovoPedidoService(repo)

	pedido, err := s.Pagar(context.Background(), "1")

	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if pedido.Status != dominio.StatusPago {
		t.Errorf("pedido.Status = %v, wanted: %v", pedido.Status, dominio.StatusPago)
	}
}

func TestPedidoServicePagar_StatusInsuficiente(t *testing.T) {
	repo := &pedidoRepoFake{
		pedidoParaDevolver:   dominio.Pedido{ID: "1", Status: dominio.StatusPendente},
		linhasAfetadasStatus: 0,
	}
	s := NovoPedidoService(repo)

	_, err := s.Pagar(context.Background(), "1")

	if !errors.Is(err, dominio.ErrMudancasStatusInvalida) {
		t.Errorf("err = %v, wanted: %v", err, dominio.ErrMudancasStatusInvalida)
	}
}

func TestPedidoServiceCancelar_Sucesso(t *testing.T) {
	repo := &pedidoRepoFake{
		pedidoParaDevolver: dominio.Pedido{
			ID:    "1",
			Itens: []dominio.ItemPedido{{ProdutoID: "prod1", Quantidade: 2}},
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

	if pedido.Status != dominio.StatusCancelado {
		t.Errorf("pedido.Status = %v, wanted: %v", err, dominio.ErrMudancasStatusInvalida)
	}
}

func TestPedidoServiceCancelar_StatusInvalido(t *testing.T) {
	tx := &pedidoRepositorioTxFake{
		linhasAfetadasStatus: 0,
	}

	repo := &pedidoRepoFake{
		pedidoParaDevolver: dominio.Pedido{
			ID:    "1",
			Itens: []dominio.ItemPedido{{ProdutoID: "prod1", Quantidade: 2}},
		},
		tx: tx,
	}

	s := NovoPedidoService(repo)

	_, err := s.Cancelar(context.Background(), "1")

	if !errors.Is(err, dominio.ErrMudancasStatusInvalida) {
		t.Errorf("err = %v, wanted: %v", err, dominio.ErrMudancasStatusInvalida)
	}
	if tx.devolverEstoqueChamado {
		t.Error("DevolverEstoque foi chamado mesmo com a atualizacao de status falhando")
	}
}
