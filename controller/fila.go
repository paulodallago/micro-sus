package controller

import (
	"errors"
	"net"

	"microsus/model"
	"microsus/view"
)

type FilaController struct {
	ps *model.Fila
}

// constructor
func NewFilaController(ps *model.Fila) *FilaController {
	return &FilaController{ps: ps}
}

func (c *FilaController) Visualizar(conn net.Conn) error {
	fila := c.ps.ListarFila()
	return view.HTMLFila(conn, fila)
}

func (c *FilaController) ChamarProximo(conn net.Conn) error {
	paciente, err := c.ps.ChamarProximo()
	if err != nil {
		if errors.Is(err, model.ErrFilaVazia) {
			return view.JSONErro(conn, 404, "Nenhum paciente EM_FILA para chamar")
		}
		var transErr *model.TransitionError
		if errors.As(err, &transErr) {
			return view.JSONErro(conn, 409, transErr.Mensagem)
		}
		return view.JSONErro(conn, 500, err.Error())
	}
	return view.JSONPaciente(conn, 200, paciente)
}

func (c *FilaController) Estatisticas(conn net.Conn) error {
	stats := c.ps.Estatisticas()
	return view.JSONEstatisticas(conn, stats)
}
