package model

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"strings"
)

const (
	DefaultUsuario = "admin"
	DefaultSenha   = "admin"
)

type Manager struct {
	usuario string
	senha   string
	tokens  map[string]struct{}
}

func NewManager(usuario, senha string) *Manager {
	if usuario == "" {
		usuario = DefaultUsuario
	}
	if senha == "" {
		senha = DefaultSenha
	}
	return &Manager{
		usuario: usuario,
		senha:   senha,
		tokens:  make(map[string]struct{}),
	}
}

func (m *Manager) Autenticar(usuario, senha string) (string, bool) {
	userOK := subtle.ConstantTimeCompare([]byte(usuario), []byte(m.usuario)) == 1
	passOK := subtle.ConstantTimeCompare([]byte(senha), []byte(m.senha)) == 1

	if !userOK || !passOK {
		return "", false
	}

	token := gerarChave()
	m.tokens[token] = struct{}{}
	return token, true
}

func (m *Manager) ValidarHeader(authHeader string) bool {
	trimmed := strings.TrimSpace(authHeader)
	if trimmed == "" {
		return false
	}

	_, ok := m.tokens[trimmed]
	if ok {
		return true
	}

	return false
}

func gerarChave() string {
	b := make([]byte, 12)

	_, err := rand.Read(b)
	if err != nil {
		return "a1b2c3d4e5f6"
	}
	return hex.EncodeToString(b)
}
