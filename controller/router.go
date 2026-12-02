package controller

import (
	"net"

	"microsus/model"
	http "microsus/server"
	"microsus/view"
)

type Router struct {
	auth     *model.Manager
	authCtrl *AuthController
	pacCtrl  *PacienteController
	filaCtrl *FilaController
}

func NewRouter(ps *model.Fila, authMgr *model.Manager) *Router {
	return &Router{
		auth:     authMgr,
		authCtrl: NewAuthController(authMgr),
		pacCtrl:  NewPacienteController(ps),
		filaCtrl: NewFilaController(ps),
	}
}

func (r *Router) Handle(conn net.Conn, req *http.Request) error {
	segments := splitPathSegments(req.Path)

	switch {

	// POST /login
	case len(segments) == 1 && segments[0] == "login":
		if req.Method != "POST" {
			return view.JSONErro(conn, 405, "Método não permitido para /login", [2]string{"Allow", "POST"})
		}
		return r.authCtrl.Login(conn, req)

	// POST /pacientes
	case len(segments) == 1 && segments[0] == "pacientes":
		if req.Method != "POST" {
			return view.JSONErro(conn, 405, "Método não permitido para /pacientes", [2]string{"Allow", "POST"})
		}
		if !Autorizar(conn, req, r.auth) {
			return nil
		}
		return r.pacCtrl.Cadastrar(conn, req)

	// GET /fila
	case len(segments) == 1 && segments[0] == "fila":
		if req.Method != "GET" {
			return view.JSONErro(conn, 405, "Método não permitido para /fila", [2]string{"Allow", "GET"})
		}
		return r.filaCtrl.Visualizar(conn)

	// POST /chamar
	case len(segments) == 1 && segments[0] == "chamar":
		if req.Method != "POST" {
			return view.JSONErro(conn, 405, "Método não permitido para /chamar", [2]string{"Allow", "POST"})
		}
		if !Autorizar(conn, req, r.auth) {
			return nil
		}
		return r.filaCtrl.ChamarProximo(conn)

	// GET /estatisticas
	case len(segments) == 1 && segments[0] == "estatisticas":
		if req.Method != "GET" {
			return view.JSONErro(conn, 405, "Método não permitido para /estatisticas", [2]string{"Allow", "GET"})
		}
		return r.filaCtrl.Estatisticas(conn)

	// GET /pacientes/{id}
	case len(segments) == 2 && segments[0] == "pacientes":
		id, ok := parsePositiveID(segments[1])
		if !ok {
			return view.JSONErro(conn, 404, "Paciente não encontrado")
		}
		if req.Method != "GET" {
			return view.JSONErro(conn, 405, "Método não permitido para /pacientes/{id}", [2]string{"Allow", "GET"})
		}
		return r.pacCtrl.Consultar(conn, id)

	// POST /pacientes/{id}/finalizar
	case len(segments) == 3 && segments[0] == "pacientes" && segments[2] == "finalizar":
		id, ok := parsePositiveID(segments[1])
		if !ok {
			return view.JSONErro(conn, 404, "Paciente não encontrado")
		}
		if req.Method != "POST" {
			return view.JSONErro(conn, 405, "Método não permitido para /pacientes/{id}/finalizar", [2]string{"Allow", "POST"})
		}
		if !Autorizar(conn, req, r.auth) {
			return nil
		}
		return r.pacCtrl.Finalizar(conn, req, id)

	default:
		return view.JSONErro(conn, 404, "Rota não encontrada")
	}
}
