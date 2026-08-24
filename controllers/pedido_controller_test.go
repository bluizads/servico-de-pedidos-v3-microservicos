package controllers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"servico-de-pedidos-v3-microservicos/internal/pedidos/dominio"
)

type pedidoRepoFake struct {
	pedido         dominio.Pedido
	pedidos        []dominio.Pedido
	err            error
	criarChamado   bool
	limitRecebido  int
	offsetRecebido int
}

func (f *pedidoRepoFake) Criar(ctx context.Context, req dominio.CriarPedidoRequest) (dominio.Pedido, error) {
	f.criarChamado = true
	return f.pedido, f.err
}
func (f *pedidoRepoFake) Listar(ctx context.Context, limit int, offset int) ([]dominio.Pedido, error) {
	f.limitRecebido = limit
	f.offsetRecebido = offset
	return f.pedidos, f.err
}
func (f *pedidoRepoFake) BuscarPorID(ctx context.Context, id string) (dominio.Pedido, error) {
	return f.pedido, f.err
}
func (f *pedidoRepoFake) Pagar(ctx context.Context, id string) (dominio.Pedido, error) {
	return f.pedido, f.err
}
func (f *pedidoRepoFake) Cancelar(ctx context.Context, id string) (dominio.Pedido, error) {
	return f.pedido, f.err
}

func TestResponderErroPedido(t *testing.T) {
	casos := []struct {
		nome     string
		erro     error
		esperado int
	}{
		{"sucesso", nil, http.StatusOK},
		{"pedido nao encontrado", dominio.ErrPedidoNaoEncontrado, http.StatusNotFound},
		{"cliente nao encontrado", dominio.ErrClienteNaoEncontrado, http.StatusNotFound},
		{"produto nao encontrado", dominio.ErrProdutoNaoEncontrado, http.StatusNotFound},
		{"estoque insuficiente", dominio.ErrEstoqueInsuficiente, http.StatusConflict},
		{"status invalido", dominio.ErrMudancasStatusInvalida, http.StatusConflict},
		{"quantidade invalida", dominio.ErrQuantidadeInvalida, http.StatusBadRequest},
		{"pedido vazio", dominio.ErrPedidoVazio, http.StatusBadRequest},
		{"cliente invalido", dominio.ErrClienteInvalido, http.StatusBadRequest},
		{"erro embrulhado", fmt.Errorf("ao buscar: %w", dominio.ErrPedidoNaoEncontrado), http.StatusNotFound},
		{"erro desconhecido", errors.New("banco caiu"), http.StatusInternalServerError},
	}

	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			controller := NovoPedidoController(&pedidoRepoFake{})
			gravar := httptest.NewRecorder()

			controller.responderErroPedido(gravar, caso.erro, dominio.Pedido{}, http.StatusOK)

			if gravar.Code != caso.esperado {
				t.Errorf("erro %v: status = %d, esperado %d", caso.erro, gravar.Code, caso.esperado)
			}
		})
	}
}

func TestLerInteiroOpcional(t *testing.T) {
	casos := []struct {
		nome     string
		url      string
		esperado int
		ok       bool
	}{
		{"ausente vira padrao", "/pedidos", 10, true},
		{"valor valido", "/pedidos?limit=5", 5, true},
		{"nao numero e invalido", "/pedidos?limit=abc", 10, false},
		{"negativo e invalido", "/pedidos?limit=-1", 10, false},
		{"zero e valido", "/pedidos?limit=0", 0, true},
	}

	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, caso.url, nil)
			got, ok := lerInteiroOpcional(req, "limit", 10)

			if ok != caso.ok {
				t.Fatalf("%s: ok = %v, esperado %v", caso.url, ok, caso.ok)
			}

			if ok && got != caso.esperado {
				t.Errorf("%s: lerInteiroOpcional = %d, esperado %d", caso.url, got, caso.esperado)
			}
		})
	}
}

func TestCriarPedido_JSONInvalido(t *testing.T) {
	fake := &pedidoRepoFake{}
	controller := NovoPedidoController(fake)

	req := httptest.NewRequest(http.MethodPost, "/pedidos", strings.NewReader("{"))
	gravar := httptest.NewRecorder()
	controller.Criar(gravar, req)

	if gravar.Code != http.StatusBadRequest {
		t.Errorf("status = %d, esperado: 400", gravar.Code)
	}
	if fake.criarChamado {
		t.Error("repositorio NAO deveria ter sido chamado com JSON invalido")
	}
}

func TestCriarPedido_SemClienteID(t *testing.T) {
	controller := NovoPedidoController(&pedidoRepoFake{})
	req := httptest.NewRequest(http.MethodPost, "/pedidos",
		strings.NewReader(`{"itens":[{"produtoId":"p1","quantidade":2}]}`))
	gravar := httptest.NewRecorder()
	controller.Criar(gravar, req)

	if gravar.Code != http.StatusBadRequest {
		t.Errorf("status = %d, esperado: 400", gravar.Code)
	}
}

func TestCriarPedido_SemItens(t *testing.T) {
	controller := NovoPedidoController(&pedidoRepoFake{})
	req := httptest.NewRequest(http.MethodPost, "/pedidos",
		strings.NewReader(`{"clienteId":"c1","itens":[]}`))
	gravar := httptest.NewRecorder()
	controller.Criar(gravar, req)

	if gravar.Code != http.StatusBadRequest {
		t.Errorf("status = %d, esperado: 400", gravar.Code)
	}
}

func TestCriarPedido_Sucesso(t *testing.T) {
	fake := &pedidoRepoFake{pedido: dominio.Pedido{ID: "1", ClienteID: "c1"}}
	controller := NovoPedidoController(fake)
	req := httptest.NewRequest(http.MethodPost, "/pedidos",
		strings.NewReader(`{"clienteId":"c1","itens":[{"produtoId":"p1","quantidade":2}]}`))
	gravar := httptest.NewRecorder()
	controller.Criar(gravar, req)

	if gravar.Code != http.StatusCreated {
		t.Errorf("status = %d, esperado: 201", gravar.Code)
	}
}

func TestListarPedidos_Sucesso(t *testing.T) {
	fake := &pedidoRepoFake{pedidos: []dominio.Pedido{{ID: "1"}}}
	controller := NovoPedidoController(fake)
	req := httptest.NewRequest(http.MethodGet, "/pedidos", nil)
	gravar := httptest.NewRecorder()
	controller.Listar(gravar, req)

	if gravar.Code != http.StatusOK {
		t.Errorf("status = %d, esperado: 200", gravar.Code)
	}
}

func TestListarPedidos_Erro(t *testing.T) {
	fake := &pedidoRepoFake{err: errors.New("falha")}
	controller := NovoPedidoController(fake)
	req := httptest.NewRequest(http.MethodGet, "/pedidos", nil)
	gravar := httptest.NewRecorder()
	controller.Listar(gravar, req)

	if gravar.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, esperado: 500", gravar.Code)
	}
}

func TestListarPedidos_LimitInvalido(t *testing.T) {
	fake := &pedidoRepoFake{err: errors.New("falha")}
	controller := NovoPedidoController(fake)
	req := httptest.NewRequest(http.MethodGet, "/pedidos?limit=abc", nil)
	gravar := httptest.NewRecorder()
	controller.Listar(gravar, req)

	if gravar.Code != http.StatusBadRequest {
		t.Errorf("status = %d, esperado: 400", gravar.Code)
	}
}

func TestListarPedidos_UsaLimitEOffset(t *testing.T) {
	fake := &pedidoRepoFake{}
	controller := NovoPedidoController(fake)
	req := httptest.NewRequest(http.MethodGet, "/pedidos?limit=5&offset=20", nil)
	gravar := httptest.NewRecorder()
	controller.Listar(gravar, req)

	if fake.limitRecebido != 5 {
		t.Errorf("limit recebido = %d, esperado 5", fake.limitRecebido)
	}
	if fake.offsetRecebido != 20 {
		t.Errorf("offset recebido = %d, esperado 20", fake.offsetRecebido)
	}
}

func TestBuscarPedido_Sucesso(t *testing.T) {
	fake := &pedidoRepoFake{pedido: dominio.Pedido{ID: "1"}}
	controller := NovoPedidoController(fake)
	req := httptest.NewRequest(http.MethodGet, "/pedidos/1", nil)
	gravar := httptest.NewRecorder()
	controller.BuscarPorID(gravar, req)

	if gravar.Code != http.StatusOK {
		t.Errorf("status = %d, esperado: 200", gravar.Code)
	}
}

func TestBuscarPedido_NaoEncontrado(t *testing.T) {
	fake := &pedidoRepoFake{err: dominio.ErrPedidoNaoEncontrado}
	controller := NovoPedidoController(fake)
	req := httptest.NewRequest(http.MethodGet, "/pedidos/xyz", nil)
	gravar := httptest.NewRecorder()
	controller.BuscarPorID(gravar, req)

	if gravar.Code != http.StatusNotFound {
		t.Errorf("status = %d, esperado: 404", gravar.Code)
	}
}

func TestPagarPedido_Sucesso(t *testing.T) {
	fake := &pedidoRepoFake{pedido: dominio.Pedido{ID: "1"}}
	controller := NovoPedidoController(fake)
	req := httptest.NewRequest(http.MethodPost, "/pedidos/1/pagar", nil)
	gravar := httptest.NewRecorder()
	controller.Pagar(gravar, req)

	if gravar.Code != http.StatusOK {
		t.Errorf("status = %d, esperado: 200", gravar.Code)
	}
}

func TestPagarPedido_StatusInvalido(t *testing.T) {
	fake := &pedidoRepoFake{err: dominio.ErrMudancasStatusInvalida}
	controller := NovoPedidoController(fake)
	req := httptest.NewRequest(http.MethodPost, "/pedidos/1/pagar", nil)
	gravar := httptest.NewRecorder()
	controller.Pagar(gravar, req)

	if gravar.Code != http.StatusConflict {
		t.Errorf("status = %d, esperado: 409", gravar.Code)
	}
}

func TestCancelarPedido_Sucesso(t *testing.T) {
	fake := &pedidoRepoFake{pedido: dominio.Pedido{ID: "1"}}
	controller := NovoPedidoController(fake)
	req := httptest.NewRequest(http.MethodPost, "/pedidos/1/cancelar", nil)
	gravar := httptest.NewRecorder()
	controller.Cancelar(gravar, req)

	if gravar.Code != http.StatusOK {
		t.Errorf("status = %d, esperado: 200", gravar.Code)
	}
}

func TestCancelarPedido_NaoEncontrado(t *testing.T) {
	fake := &pedidoRepoFake{err: dominio.ErrPedidoNaoEncontrado}
	controller := NovoPedidoController(fake)
	req := httptest.NewRequest(http.MethodPost, "/pedidos/1/cancelar", nil)
	gravar := httptest.NewRecorder()
	controller.Cancelar(gravar, req)

	if gravar.Code != http.StatusNotFound {
		t.Errorf("status = %d, esperado: 404", gravar.Code)
	}
}
