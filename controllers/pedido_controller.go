package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"servico-de-pedidos-v3-microservicos/internal/pedidos/dominio"
	//"servico-de-pedidos-v3-microservicos/repository"
)

type PedidoRepo interface {
	Criar(ctx context.Context, req dominio.CriarPedidoRequest) (dominio.Pedido, error)
	Listar(ctx context.Context, limit int, offset int) ([]dominio.Pedido, error)
	BuscarPorID(ctx context.Context, id string) (dominio.Pedido, error)
	Pagar(ctx context.Context, id string) (dominio.Pedido, error)
	Cancelar(ctx context.Context, id string) (dominio.Pedido, error)
}

type PedidoController struct {
	//repo *repository.PedidoRepository
	repo PedidoRepo // trocando repositorio para interface
}

func NovoPedidoController(repo PedidoRepo) *PedidoController {
	return &PedidoController{repo: repo}
}

// POST pedidos
func (c *PedidoController) Criar(w http.ResponseWriter, r *http.Request) {
	var req dominio.CriarPedidoRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		responderErro(w, http.StatusBadRequest, "JSON invalido")
		return
	}

	if req.ClienteID == "" {
		responderErro(w, http.StatusBadRequest, "clienteId e obrigatorio")
		return
	}
	if len(req.Itens) == 0 {
		responderErro(w, http.StatusBadRequest, "o pedido precisa ter pelo menos um item")
		return
	}

	pedido, err := c.repo.Criar(r.Context(), req)
	c.responderErroPedido(w, err, pedido, http.StatusCreated)
}

// GET pedidos (limit e offset)
func (c *PedidoController) Listar(w http.ResponseWriter, r *http.Request) {
	limit, ok := lerInteiroOpcional(r, "limit", 10)
	if !ok {
		responderErro(w, http.StatusBadRequest, "limit invalido")
		return
	}

	offset, ok := lerInteiroOpcional(r, "offset", 0)
	if !ok {
		responderErro(w, http.StatusBadRequest, "offset invalido")
		return
	}

	pedidos, err := c.repo.Listar(r.Context(), limit, offset)
	if err != nil {
		responderErroInterno(w, err)
		return
	}

	responderJSON(w, http.StatusOK, pedidos)
}

// GET pedidos id
func (c *PedidoController) BuscarPorID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	pedido, err := c.repo.BuscarPorID(r.Context(), id)
	c.responderErroPedido(w, err, pedido, http.StatusOK)
}

// POST pedidos id -> pagar
func (c *PedidoController) Pagar(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	pedido, err := c.repo.Pagar(r.Context(), id)
	c.responderErroPedido(w, err, pedido, http.StatusOK)
}

// POST /pedidos id -> cancelar
func (c *PedidoController) Cancelar(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	pedido, err := c.repo.Cancelar(r.Context(), id)
	c.responderErroPedido(w, err, pedido, http.StatusOK)
}

// traducao dos erros
func (c *PedidoController) responderErroPedido(w http.ResponseWriter, err error, pedido dominio.Pedido, statusSucesso int) {
	switch {
	case err == nil:
		responderJSON(w, statusSucesso, pedido)
		// 200

	case errors.Is(err, dominio.ErrPedidoNaoEncontrado),
		errors.Is(err, dominio.ErrClienteNaoEncontrado),
		errors.Is(err, dominio.ErrProdutoNaoEncontrado):
		responderErro(w, http.StatusNotFound, err.Error())
		// 404

	case errors.Is(err, dominio.ErrEstoqueInsuficiente),
		errors.Is(err, dominio.ErrMudancasStatusInvalida):
		responderErro(w, http.StatusConflict, err.Error())
		//409

	case errors.Is(err, dominio.ErrQuantidadeInvalida),
		errors.Is(err, dominio.ErrPedidoVazio),
		errors.Is(err, dominio.ErrClienteInvalido):
		responderErro(w, http.StatusBadRequest, err.Error())
		// 400

	default:
		responderErroInterno(w, err)
		//500
	}
}

// ler da URL
func lerInteiroOpcional(r *http.Request, nome string, padrao int) (int, bool) {
	valor := r.URL.Query().Get(nome)
	if valor == "" {
		return padrao, true
	}

	numero, err := strconv.Atoi(valor)
	if err != nil || numero < 0 {
		return 0, false
	}

	return numero, true
}
