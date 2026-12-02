package server

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
)

const (
	MaxHeaderLines = 100
	MaxLineBytes   = 16 * 1024
	MaxBodyBytes   = 1 * 1024 * 1024
)

type ParseError struct {
	Status  int
	Message string
}

func (e *ParseError) Error() string {
	return e.Message
}

type Request struct {
	Method    string
	RawTarget string
	Path      string
	Query     string
	Version   string
	Headers   map[string]string
	Body      []byte
}

func (r *Request) Header(name string) string {
	if r.Headers == nil {
		return ""
	}
	return r.Headers[strings.ToLower(name)]
}

// ReadRequest lê e interpreta uma requisição HTTP/1.1 diretamente da conexão TCP.
func ReadRequest(conn net.Conn) (*Request, error) {
	reader := bufio.NewReaderSize(conn, 8192)

	var requestLine string
	for {
		line, err := readLineCRLF(reader)
		if err != nil {
			return nil, err
		}
		if line == "" {
			continue
		}
		requestLine = line
		break
	}

	parts := strings.Split(requestLine, " ")
	if len(parts) != 3 {
		return nil, &ParseError{Status: 400, Message: "request line inválida"}
	}

	method := strings.TrimSpace(parts[0])
	rawTarget := strings.TrimSpace(parts[1])
	version := strings.TrimSpace(parts[2])

	if method == "" || rawTarget == "" {
		return nil, &ParseError{Status: 400, Message: "método ou URI ausente na request line"}
	}
	if !strings.HasPrefix(version, "HTTP/1.") {
		return nil, &ParseError{Status: 400, Message: "versão HTTP inválida ou não suportada"}
	}

	path, query := splitTarget(rawTarget)
	if !strings.HasPrefix(path, "/") {
		return nil, &ParseError{Status: 400, Message: "path da requisição inválido"}
	}

	headers := make(map[string]string)
	for i := 0; i < MaxHeaderLines; i++ {
		line, err := readLineCRLF(reader)
		if err != nil {
			return nil, &ParseError{Status: 400, Message: "erro ao ler headers HTTP"}
		}
		if line == "" {
			break
		}
		colonIdx := strings.IndexByte(line, ':')
		if colonIdx <= 0 {
			return nil, &ParseError{Status: 400, Message: "header HTTP malformado"}
		}
		key := strings.ToLower(strings.TrimSpace(line[:colonIdx]))
		val := strings.TrimSpace(line[colonIdx+1:])
		if key == "" {
			return nil, &ParseError{Status: 400, Message: "nome de header vazio"}
		}
		if existing, exists := headers[key]; exists {
			if key == "content-length" && existing != val {
				return nil, &ParseError{Status: 400, Message: "headers Content-Length conflitantes"}
			}
		}
		headers[key] = val
		if i == MaxHeaderLines-1 {
			return nil, &ParseError{Status: 400, Message: "quantidade excessiva de headers"}
		}
	}

	if te, ok := headers["transfer-encoding"]; ok && strings.Contains(strings.ToLower(te), "chunked") {
		return nil, &ParseError{Status: 501, Message: "Transfer-Encoding chunked não suportado; informe Content-Length"}
	}

	var body []byte
	if clRaw, ok := headers["content-length"]; ok {
		contentLength, err := strconv.Atoi(clRaw)
		if err != nil || contentLength < 0 {
			return nil, &ParseError{Status: 400, Message: "Content-Length inválido"}
		}
		if contentLength > MaxBodyBytes {
			return nil, &ParseError{Status: 413, Message: "corpo da requisição excede o limite permitido"}
		}
		if contentLength > 0 {
			body = make([]byte, contentLength)
			if _, err := io.ReadFull(reader, body); err != nil {
				return nil, &ParseError{Status: 400, Message: "corpo da requisição incompleto em relação ao Content-Length"}
			}
		}
	}

	return &Request{
		Method:    strings.ToUpper(method),
		RawTarget: rawTarget,
		Path:      path,
		Query:     query,
		Version:   version,
		Headers:   headers,
		Body:      body,
	}, nil
}

func readLineCRLF(reader *bufio.Reader) (string, error) {
	var buf bytes.Buffer
	for {
		chunk, isPrefix, err := reader.ReadLine()
		if err != nil {
			if errors.Is(err, io.EOF) && buf.Len() > 0 {
				return buf.String(), nil
			}
			return "", err
		}
		buf.Write(chunk)
		if buf.Len() > MaxLineBytes {
			return "", &ParseError{Status: 400, Message: "linha HTTP excede o tamanho máximo"}
		}
		if !isPrefix {
			break
		}
	}
	return buf.String(), nil
}

func splitTarget(rawTarget string) (string, string) {
	path := rawTarget
	query := ""
	if qIdx := strings.IndexByte(rawTarget, '?'); qIdx >= 0 {
		path = rawTarget[:qIdx]
		query = rawTarget[qIdx+1:]
	}
	if len(path) > 1 {
		path = strings.TrimRight(path, "/")
		if path == "" {
			path = "/"
		}
	}
	return path, query
}

// WriteResponse monta e envia uma resposta HTTP/1.1 válida no socket TCP.
func WriteResponse(conn net.Conn, status int, contentType string, body []byte, extraHeaders ...[2]string) error {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "HTTP/1.1 %d %s\r\n", status, statusReason(status))
	if contentType != "" {
		fmt.Fprintf(&buf, "Content-Type: %s\r\n", contentType)
	}
	fmt.Fprintf(&buf, "Content-Length: %d\r\n", len(body))
	buf.WriteString("Connection: close\r\n")
	for _, h := range extraHeaders {
		fmt.Fprintf(&buf, "%s: %s\r\n", h[0], h[1])
	}
	buf.WriteString("\r\n")
	if len(body) > 0 {
		buf.Write(body)
	}

	return writeAll(conn, buf.Bytes())
}

// WriteJSON serializa payload como JSON e envia a resposta HTTP/1.1.
func WriteJSON(conn net.Conn, status int, payload any, extraHeaders ...[2]string) error {
	data, err := json.Marshal(payload)
	if err != nil {
		fallback := []byte(`{"erro":"erro interno ao serializar JSON"}`)
		return WriteResponse(conn, 500, "application/json; charset=utf-8", fallback)
	}
	return WriteResponse(conn, status, "application/json; charset=utf-8", data, extraHeaders...)
}

// WriteHTML envia uma resposta HTML HTTP/1.1.
func WriteHTML(conn net.Conn, status int, htmlBody string) error {
	return WriteResponse(conn, status, "text/html; charset=utf-8", []byte(htmlBody))
}

// WriteError envia uma resposta JSON padronizada de erro.
func WriteError(conn net.Conn, status int, mensagem string, extraHeaders ...[2]string) error {
	return WriteJSON(conn, status, map[string]string{"erro": mensagem}, extraHeaders...)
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
