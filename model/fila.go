package model

import "time"

type Fila struct {
	proximoID int
	pacientes map[int]*Paciente
	ordemIDs  []int
	filas     map[Prioridade][]int
	nowFunc   func() time.Time
}

func NovoFila() *Fila {
	return &Fila{
		proximoID: 1,
		pacientes: make(map[int]*Paciente),
		filas: map[Prioridade][]int{
			PrioridadeVermelho: nil,
			PrioridadeAmarelo:  nil,
			PrioridadeVerde:    nil,
		},
		nowFunc: time.Now,
	}
}

type Estatisticas struct {
	TotalPorEstado     map[Estado]int     `json:"totalPorEstado"`
	TotalPorPrioridade map[Prioridade]int `json:"totalPorPrioridade"`
	TotalGeral         int                `json:"totalGeral"`
}

func (ps *Fila) Estatisticas() Estatisticas {
	stats := Estatisticas{
		TotalPorEstado: map[Estado]int{
			EstadoEmFila:        0,
			EstadoEmAtendimento: 0,
			EstadoAtendido:      0,
		},
		TotalPorPrioridade: map[Prioridade]int{
			PrioridadeVermelho: 0,
			PrioridadeAmarelo:  0,
			PrioridadeVerde:    0,
		},
		TotalGeral: len(ps.pacientes),
	}
	for _, id := range ps.ordemIDs {
		p := ps.pacientes[id]
		stats.TotalPorEstado[p.Estado]++
		stats.TotalPorPrioridade[p.Prioridade]++
	}
	return stats
}
