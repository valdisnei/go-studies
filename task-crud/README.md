# task-crud

API REST sem framework, com arquitetura em camadas e persistência em arquivo.

## Como rodar

```bash
go run ./cmd/server
curl http://localhost:8080/tasks
go test -race ./...
```

## Estrutura

```
cmd/server/     wiring: cria store, injeta, sobe o servidor (~20 linhas)
internal/task/  domínio — não importa nada além da stdlib
internal/web/   handlers, middleware e a interface Store que consome
```

As dependências apontam numa direção só: `web → task`. Trocar HTTP por
gRPC não exigiria mudanças no domínio.

## Aprendizados

- Middleware quebrado não gera erro: engole o pipeline e responde 200 vazio.
  A assinatura do bug é duração em nanossegundos e corpo vazio.
- Testes pressionam o design: só foi possível isolá-los depois de remover
  o estado global e o caminho de arquivo hardcoded.
- Com a interface `Store`, testar o caminho 500 (falha de persistência)
  virou trivial — basta um fake que retorna erro.