package model

import "errors"

type Prioridade string

const (
	PrioridadeVermelho Prioridade = "vermelho"
	PrioridadeAmarelo  Prioridade = "amarelo"
	PrioridadeVerde    Prioridade = "verde"
)

type Estado string

const (
	EstadoEmFila        Estado = "EM_FILA"
	EstadoEmAtendimento Estado = "EM_ATENDIMENTO"
	EstadoAtendido      Estado = "ATENDIDO"
)

// erros

var (
	ErrPacienteNaoEncontrado = errors.New("paciente não encontrado")
	ErrFilaVazia             = errors.New("nenhum paciente na fila de espera")
	ErrTransicaoInvalida     = errors.New("transição de estado inválida")
	ErrValidacao             = errors.New("dados inválidos")
)

type TransitionError struct{ Mensagem string } // 409

func (e *TransitionError) Error() string { return e.Mensagem }
func (e *TransitionError) Unwrap() error { return ErrTransicaoInvalida }

type ValidationError struct{ Mensagem string } //400

func (e *ValidationError) Error() string { return e.Mensagem }
func (e *ValidationError) Unwrap() error { return ErrValidacao }
