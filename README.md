# MicroSUS — Servidor HTTP de Fila de Pronto-Socorro

Servidor HTTP/1.1 construído sobre sockets TCP em Go (sem uso de net/http ou frameworks HTTP), com fila de prioridade (vermelho > amarelo > verde, FIFO dentro da mesma prioridade), máquina de estados por paciente e autenticação via POST /login (bônus).

### Bônus implementado: autenticação

Credenciais padrão do bônus de autenticação (POST /login):

- usuario: admin
- senha: admin

## Rotas Disponíveis

| Método | Rota                      | Auth | Descrição                                     |
| :----- | :------------------------ | :--- | :-------------------------------------------- |
| POST   | /login                    | Não  | Autentica e retorna {"chave": "..."}          |
| POST   | /pacientes                | Sim  | Cadastra paciente (EM_FILA)                   |
| GET    | /fila                     | Não  | Retorna página HTML da fila ordenada          |
| GET    | /pacientes/{id}           | Não  | Consulta dados de um paciente (JSON)          |
| POST   | /chamar                   | Sim  | Chama próximo da fila (EM_ATENDIMENTO)        |
| POST   | /pacientes/{id}/finalizar | Sim  | Finaliza atendimento (ATENDIDO)               |
| GET    | /estatisticas             | Não  | Retorna totais por estado, prioridade e geral |
