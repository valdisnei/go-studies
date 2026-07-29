# go-scraper

Worker pool concorrente que verifica o status de uma lista de URLs,
reportando código HTTP e tempo de resposta.

## Como rodar

```bash
go run .
```

## Arquitetura

urls → jobs channel → [3 workers] → results channel → main

- Pool fixo de workers limita a concorrência (não é uma goroutine por URL)
- Erros trafegam como dados no `Result`, sem derrubar o pipeline
- `context.WithTimeout` global aborta requisições em andamento

## Conceitos exercitados

- Goroutines e o modelo M:N
- Channels direcionais (`<-chan` / `chan<-`) como contrato de fluxo
- `sync.WaitGroup` + `close(results)` para encerramento em cascata
- `http.NewRequestWithContext` para cancelamento cirúrgico
- Validado com `go run -race .`

## Aprendizados

Rodar as 9 URLs sequencialmente levaria ~2.5s; com 3 workers, ~950ms —
as esperas de rede se sobrepõem. Ordem de saída não é determinística:
o pool promete throughput, não ordem.
