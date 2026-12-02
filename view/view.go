package view

import (
	"encoding/json"
	"fmt"
	"html"
	"net"
	"strings"

	"microsus/model"
)

type RespostaErro struct {
	Erro string `json:"erro"`
}

type RespostaChave struct {
	Chave string `json:"chave"`
}

func JSONPaciente(conn net.Conn, status int, p *model.Paciente) error {
	return writeJSON(conn, status, p)
}

func JSONChave(conn net.Conn, chave string) error {
	return writeJSON(conn, 200, RespostaChave{Chave: chave})
}

func JSONEstatisticas(conn net.Conn, stats model.Estatisticas) error {
	return writeJSON(conn, 200, stats)
}

func JSONErro(conn net.Conn, status int, mensagem string, extraHeaders ...[2]string) error {
	return writeJSON(conn, status, RespostaErro{Erro: mensagem}, extraHeaders...)
}

func HTMLFila(conn net.Conn, fila []*model.Paciente) error {
	var rows strings.Builder
	for i, p := range fila {
		badgeClass := "badge-verde"
		switch p.Prioridade {
		case model.PrioridadeVermelho:
			badgeClass = "badge-vermelho"
		case model.PrioridadeAmarelo:
			badgeClass = "badge-amarelo"
		}
		fmt.Fprintf(&rows,
			"<tr><td>%d</td><td>#%d</td><td>%s</td><td>%s</td><td><span class=\"badge %s\">%s</span></td><td>%s</td><td>%s</td></tr>",
			i+1,
			p.ID,
			html.EscapeString(p.Nome),
			html.EscapeString(p.Sintoma),
			badgeClass,
			html.EscapeString(strings.ToUpper(string(p.Prioridade))),
			html.EscapeString(string(p.Estado)),
			html.EscapeString(p.HoraChegada),
		)
	}

	corpoTabela := rows.String()
	if len(fila) == 0 {
		corpoTabela = `<tr><td colspan="7" class="empty">Nenhum paciente aguardando na fila no momento.</td></tr>`
	}

	page := fmt.Sprintf(`<!DOCTYPE html>
<html lang="pt-BR">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>MicroSUS — Fila de Atendimento</title>
  <style>
    body { font-family: system-ui, -apple-system, sans-serif; margin: 2rem auto; max-width: 960px; padding: 0 1rem; color: #1f2937; background: #f9fafb; }
    header { display: flex; justify-content: space-between; align-items: baseline; margin-bottom: 1.5rem; border-bottom: 2px solid #e5e7eb; padding-bottom: 0.75rem; }
    h1 { margin: 0; font-size: 1.5rem; color: #111827; }
    .meta { color: #6b7280; font-size: 0.9rem; }
    table { width: 100%%; border-collapse: collapse; background: #ffffff; border-radius: 8px; overflow: hidden; box-shadow: 0 1px 3px rgba(0,0,0,0.08); }
    th, td { padding: 0.75rem 1rem; text-align: left; border-bottom: 1px solid #e5e7eb; }
    th { background: #f3f4f6; font-size: 0.85rem; text-transform: uppercase; letter-spacing: 0.03em; color: #374151; }
    tr:last-child td { border-bottom: none; }
    .badge { display: inline-block; padding: 0.2rem 0.6rem; border-radius: 9999px; font-size: 0.78rem; font-weight: 700; }
    .badge-vermelho { background: #fee2e2; color: #991b1b; }
    .badge-amarelo { background: #fef3c7; color: #92400e; }
    .badge-verde { background: #dcfce7; color: #166534; }
    .empty { text-align: center; color: #6b7280; padding: 2rem; }
  </style>
</head>
<body>
  <header>
    <h1>MicroSUS — Fila de Pronto-Socorro</h1>
    <span class="meta">Pacientes em espera: <strong>%d</strong></span>
  </header>
  <table>
    <thead>
      <tr>
        <th>Posição</th>
        <th>ID</th>
        <th>Paciente</th>
        <th>Sintoma</th>
        <th>Prioridade</th>
        <th>Estado</th>
        <th>Hora de Chegada</th>
      </tr>
    </thead>
    <tbody>
      %s
    </tbody>
  </table>
</body>
</html>`, len(fila), corpoTabela)

	return writeHTML(conn, 200, page)
}

func writeJSON(conn net.Conn, status int, payload any, extraHeaders ...[2]string) error {
	data, err := json.Marshal(payload)
	if err != nil {
		fallback := []byte(`{"erro":"erro interno ao serializar JSON"}`)
		return writeResponse(conn, 500, "application/json; charset=utf-8", fallback)
	}
	return writeResponse(conn, status, "application/json; charset=utf-8", data, extraHeaders...)
}

func writeHTML(conn net.Conn, status int, body string) error {
	return writeResponse(conn, status, "text/html; charset=utf-8", []byte(body))
}

func writeResponse(conn net.Conn, status int, contentType string, body []byte, extraHeaders ...[2]string) error {
	var sb strings.Builder
	fmt.Fprintf(&sb, "HTTP/1.1 %d %s\r\n", status, statusReason(status))
	if contentType != "" {
		fmt.Fprintf(&sb, "Content-Type: %s\r\n", contentType)
	}
	fmt.Fprintf(&sb, "Content-Length: %d\r\n", len(body))
	sb.WriteString("Connection: close\r\n")
	for _, h := range extraHeaders {
		fmt.Fprintf(&sb, "%s: %s\r\n", h[0], h[1])
	}
	sb.WriteString("\r\n")

	raw := []byte(sb.String())
	raw = append(raw, body...)
	return writeAll(conn, raw)
}

func writeAll(conn net.Conn, data []byte) error {
	total := 0
	for total < len(data) {
		n, err := conn.Write(data[total:])
		if err != nil {
			return err
		}
		total += n
	}
	return nil
}

func statusReason(code int) string {
	switch code {
	case 200:
		return "OK"
	case 201:
		return "Created"
	case 400:
		return "Bad Request"
	case 401:
		return "Unauthorized"
	case 403:
		return "Forbidden"
	case 404:
		return "Not Found"
	case 405:
		return "Method Not Allowed"
	case 409:
		return "Conflict"
	case 413:
		return "Payload Too Large"
	case 500:
		return "Internal Server Error"
	case 501:
		return "Not Implemented"
	default:
		return "Unknown"
	}
}
