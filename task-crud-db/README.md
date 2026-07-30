# task-crud-db

CRUD com PostgreSQL, SQL tipado por geração de código e tracing distribuído.

## Pré-requisitos

```bash
docker run --name task-postgres \
  -e POSTGRES_USER=taskuser -e POSTGRES_PASSWORD=taskpass \
  -e POSTGRES_DB=taskdb -p 5432:5432 -d postgres:16

docker compose up -d   # Grafana + Tempo para os traces
```

## Como rodar

```bash
sqlc generate   # regenera db/ a partir de queries.sql + schema.sql
go run .
```

Traces em http://localhost:3000 (Explore → Tempo).

## Aprendizados

- O SQLC pega erros de SQL em **build time**: sintaxe inválida e coluna
  inexistente falham antes de compilar, com arquivo e linha.
- O trace revelou que o primeiro `INSERT` consumia 67% do workflow —
  cold start do pool, não custo da query.
- Trocar de driver muda os sentinelas de erro: vale testar
  `errors.Is(err, pgx.ErrNoRows)` em vez de assumir.