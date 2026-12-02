package model

import (
	"fmt"
	"strings"
	"time"
)

type Paciente struct {
	ID          int        `json:"id"`
	Nome        string     `json:"nome"`
	Sintoma     string     `json:"sintoma"`
	Prioridade  Prioridade `json:"prioridade"`
	Estado      Estado     `json:"estado"`
	HoraChegada string     `json:"horaChegada"`
	Prognostico *string    `json:"prognostico"`
}

func (ps *Fila) Cadastrar(nome, sintoma, prioridadeRaw string) (*Paciente, error) {
	nomeLimpo := strings.TrimSpace(nome)
	if nomeLimpo == "" {
		return nil, &ValidationError{Mensagem: "campo 'nome' é obrigatório"}
	}
	sintomaLimpo := strings.TrimSpace(sintoma)
	if sintomaLimpo == "" {
		return nil, &ValidationError{Mensagem: "campo 'sintoma' é obrigatório"}
	}
	prioridade, err := ValidarPrioridade(prioridadeRaw)
	if err != nil {
		return nil, err
	}

	p := &Paciente{
		ID:          ps.proximoID,
		Nome:        nomeLimpo,
		Sintoma:     sintomaLimpo,
		Prioridade:  prioridade,
		Estado:      EstadoEmFila,
		HoraChegada: ps.nowFunc().Format(time.RFC3339),
	}
	ps.proximoID++
	ps.pacientes[p.ID] = p
	ps.ordemIDs = append(ps.ordemIDs, p.ID)
	ps.filas[prioridade] = append(ps.filas[prioridade], p.ID)

	return clonar(p), nil
}

func (ps *Fila) BuscarPorID(id int) (*Paciente, error) {
	p, ok := ps.pacientes[id]
	if !ok {
		return nil, ErrPacienteNaoEncontrado
	}
	return clonar(p), nil
}

func (ps *Fila) ListarFila() []*Paciente {
	var resultado []*Paciente
	for _, prio := range []Prioridade{PrioridadeVermelho, PrioridadeAmarelo, PrioridadeVerde} {
		for _, id := range ps.filas[prio] {
			if p, ok := ps.pacientes[id]; ok && p.Estado == EstadoEmFila {
				resultado = append(resultado, clonar(p))
			}
		}
	}
	return resultado
}

func (ps *Fila) ChamarProximo() (*Paciente, error) {
	for _, prio := range []Prioridade{PrioridadeVermelho, PrioridadeAmarelo, PrioridadeVerde} {
		fila := ps.filas[prio]
		for len(fila) > 0 {
			id := fila[0]
			fila = fila[1:]
			ps.filas[prio] = fila

			p, ok := ps.pacientes[id]
			if !ok {
				continue
			}

			switch p.Estado {
			case EstadoEmFila:
				p.Estado = EstadoEmAtendimento
			case EstadoEmAtendimento:
				return nil, &TransitionError{Mensagem: "Paciente já está EM_ATENDIMENTO. Paciente já está sendo atendido."}
			case EstadoAtendido:
				return nil, &TransitionError{Mensagem: "Paciente já está ATENDIDO. Paciente já saiu do fluxo."}
			default:
				return nil, &TransitionError{Mensagem: fmt.Sprintf("Estado atual '%s' não permite iniciar atendimento.", p.Estado)}
			}

			return clonar(p), nil
		}
	}
	return nil, ErrFilaVazia
}

func (ps *Fila) FinalizarAtendimento(id int, prognostico string) (*Paciente, error) {
	progLimpo := strings.TrimSpace(prognostico)
	if progLimpo == "" {
		return nil, &ValidationError{Mensagem: "campo 'prognostico' é obrigatório"}
	}

	p, ok := ps.pacientes[id]
	if !ok {
		return nil, ErrPacienteNaoEncontrado
	}

	switch p.Estado {
	case EstadoEmAtendimento:
		p.Estado = EstadoAtendido
		p.Prognostico = &progLimpo
		return clonar(p), nil
	case EstadoEmFila:
		return nil, &TransitionError{
			Mensagem: "Paciente está EM_FILA. Não é possível finalizar sem antes chamar para atendimento.",
		}
	case EstadoAtendido:
		return nil, &TransitionError{
			Mensagem: "Paciente já está ATENDIDO. Não há transição possível.",
		}
	default:
		return nil, &TransitionError{
			Mensagem: fmt.Sprintf("Estado atual '%s' não permite finalizar atendimento.", p.Estado),
		}
	}
}

func clonar(p *Paciente) *Paciente {
	copia := *p
	if p.Prognostico != nil {
		prog := *p.Prognostico
		copia.Prognostico = &prog
	}
	return &copia
}

func ValidarPrioridade(raw string) (Prioridade, error) {
	p := Prioridade(strings.ToLower(strings.TrimSpace(raw)))
	switch p {
	case PrioridadeVermelho, PrioridadeAmarelo, PrioridadeVerde:
		return p, nil
	default:
		return "", &ValidationError{
			Mensagem: "prioridade inválida: deve ser 'vermelho', 'amarelo' ou 'verde'",
		}
	}
}
