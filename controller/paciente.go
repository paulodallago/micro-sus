package controller

import (
	"errors"
	"fmt"
	"net"

	"microsus/model"
	http "microsus/server"
	"microsus/view"
)

type PacienteController struct {
	ps *model.Fila
}

func NewPacienteController(ps *model.Fila) *PacienteController {
	return &PacienteController{ps: ps}
}

type cadastrarRequest struct {
	Nome       *string `json:"nome"`
	Sintoma    *string `json:"sintoma"`
	Prioridade *string `json:"prioridade"`
}

func (c *PacienteController) Cadastrar(conn net.Conn, req *http.Request) error {
	var payload cadastrarRequest
	if err := decodeStrictJSON(req.Body, &payload); err != nil {
		return view.JSONErro(conn, 400, err.Error())
	}
	if payload.Nome == nil || payload.Sintoma == nil || payload.Prioridade == nil {
		return view.JSONErro(conn, 400, "Campos 'nome', 'sintoma' e 'prioridade' são obrigatórios")
	}

	paciente, err := c.ps.Cadastrar(*payload.Nome, *payload.Sintoma, *payload.Prioridade)
	if err != nil {
		return view.JSONErro(conn, 400, err.Error())
	}

	return view.JSONPaciente(conn, 201, paciente)
}

func (c *PacienteController) Consultar(conn net.Conn, id int) error {
	paciente, err := c.ps.BuscarPorID(id)
	if err != nil {
		if errors.Is(err, model.ErrPacienteNaoEncontrado) {
			return view.JSONErro(conn, 404, fmt.Sprintf("Paciente %d não encontrado", id))
		}
		return view.JSONErro(conn, 500, err.Error())
	}
	return view.JSONPaciente(conn, 200, paciente)
}

type finalizarRequest struct {
	Prognostico *string `json:"prognostico"`
}

func (c *PacienteController) Finalizar(conn net.Conn, req *http.Request, id int) error {
	var payload finalizarRequest
	if err := decodeStrictJSON(req.Body, &payload); err != nil {
		return view.JSONErro(conn, 400, err.Error())
	}
	if payload.Prognostico == nil {
		return view.JSONErro(conn, 400, "Campo 'prognostico' é obrigatório")
	}

	paciente, err := c.ps.FinalizarAtendimento(id, *payload.Prognostico)
	if err != nil {
		if errors.Is(err, model.ErrPacienteNaoEncontrado) {
			return view.JSONErro(conn, 404, fmt.Sprintf("Paciente %d não encontrado", id))
		}
		var transErr *model.TransitionError
		if errors.As(err, &transErr) {
			return view.JSONErro(conn, 409, transErr.Mensagem)
		}
		var valErr *model.ValidationError
		if errors.As(err, &valErr) {
			return view.JSONErro(conn, 400, valErr.Mensagem)
		}
		return view.JSONErro(conn, 500, err.Error())
	}

	return view.JSONPaciente(conn, 200, paciente)
}
