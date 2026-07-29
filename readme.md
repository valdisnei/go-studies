# Go Studies
![Tests](https://github.com/valdisnei/go-studies/actions/workflows/test.yml/badge.svg)

Projetos construídos durante meu aprendizado de Go, partindo de
fundamentos até sistemas distribuídos com observabilidade.

## Projetos

### cli-calculator
Calculadora de linha de comando com `flag` e apenas a stdlib.
**Conceitos:** interfaces implícitas, tratamento explícito de erros,
múltiplos retornos, table-driven tests.

### go-pointers-slices
Experimentos sobre o modelo de memória do Go.
**Conceitos:** array vs slice (slice header), pointer vs value receiver,
crescimento de capacidade no `append`, nil pointer dereference.

### task-crud
API REST sem framework, com arquitetura em camadas.
**Conceitos:** middleware pattern, `cmd/` + `internal/`, interfaces
declaradas no consumidor, testes com `httptest`, `t.Parallel()` + `-race`.

### go-scraper
Worker pool concorrente com timeout global.
**Conceitos:** goroutines, channels buffered/unbuffered, `select`,
`sync.WaitGroup`, `context.WithTimeout`, backpressure.

### task-crud-db
CRUD com PostgreSQL, SQL tipado e tracing distribuído.
**Conceitos:** `pgx`, SQLC (SQL → Go em build time), OpenTelemetry,
Grafana + Tempo.

### go-grpc-tasks
Serviço gRPC com Protocol Buffers.
**Conceitos:** contrato `.proto`, geração de código, status codes,
`RWMutex`, tracing cruzando processos.
