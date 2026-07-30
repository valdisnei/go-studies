# cli-calculator

Calculadora de linha de comando construída apenas com a stdlib (`flag`).

## Como rodar

```bash
go build -o calculator .
./calculator -a=10 -b=3 -op="/"
go test -v ./...
```

## Design

Cada operação é uma struct que satisfaz a interface `Operation` — sem
nenhuma declaração de implementação. Adicionar uma operação nova exige
apenas um tipo e uma linha na factory `OperationFor`, sem tocar em `main()`.

## Aprendizados

- Divisão por zero em `float64` não gera erro em Go: retorna `NaN`
  silenciosamente. O tratamento explícito precisa ser escrito à mão.
- `http.Error`/`fmt.Errorf` não interrompem o fluxo — o `return` é seu.