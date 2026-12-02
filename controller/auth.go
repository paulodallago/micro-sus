package controller

import (
	"microsus/model"
	http "microsus/server"
	"microsus/view"
	"net"
)

type AuthController struct {
	auth *model.Manager
}

// constructor
func NewAuthController(authMgr *model.Manager) *AuthController {
	return &AuthController{auth: authMgr}
}

type loginRequest struct {
	Usuario *string `json:"usuario"`
	Senha   *string `json:"senha"`
}

func (c *AuthController) Login(conn net.Conn, req *http.Request) error {
	var payload loginRequest
	if err := decodeStrictJSON(req.Body, &payload); err != nil {
		return view.JSONErro(conn, 400, err.Error())
	}

	if payload.Usuario == nil || payload.Senha == nil {
		return view.JSONErro(conn, 400, "Campos 'usuario' e 'senha' são obrigatórios")
	}

	chave, ok := c.auth.Autenticar(*payload.Usuario, *payload.Senha)
	if !ok {
		return view.JSONErro(conn, 403, "Credenciais inválidas")
	}

	return view.JSONChave(conn, chave)
}

func Autorizar(conn net.Conn, req *http.Request, authMgr *model.Manager) bool {
	if authMgr.ValidarHeader(req.Header("Authorization")) {
		return true
	}
	_ = view.JSONErro(conn, 401, "Chave de autorização ausente ou inválida")
	return false
}
