# go-pointers-slices

Experimentos sobre o modelo de memória do Go.

## Como rodar

```bash
go run .
```

## O que cada experimento demonstra

| Experimento | Resultado |
|---|---|
| `modifyArray` vs `modifySlice` | Array copia todos os elementos; slice copia só o header (ponteiro + len + cap), então mutações propagam |
| `appendAndModify` | Quando `append` estoura a capacidade, aloca um array novo — o vínculo com o original se rompe |
| `IncrementValue` vs `IncrementPointer` | Value receiver muta uma cópia descartada; pointer receiver muta o original |
| `loadConfig(false)` | Desreferenciar ponteiro nil → `SIGSEGV`, panic não recuperável por `if x == nil` ausente |

## Conclusão

Go é 100% passagem por valor. O que muda é *o que* está sendo copiado.