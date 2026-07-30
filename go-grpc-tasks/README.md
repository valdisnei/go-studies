# go-grpc-tasks

Serviço gRPC com Protocol Buffers e tracing atravessando processos.

## Como rodar

```bash
go run ./server                      # terminal 1
go run ./client                      # terminal 2

grpcurl -plaintext -proto proto/task.proto \
  localhost:50051 task.TaskService/ListTasks
```

Para regenerar o código a partir do contrato:

```bash
protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       proto/task.proto
```

## Aprendizados

- Diferente do `net/http`, o gRPC **não** recupera panics por padrão —
  um handler que quebra derruba o processo. Recovery vai em interceptor.
- Field tags do protobuf são o contrato real: renomear campo é seguro,
  trocar número não é.
- No trace distribuído, o span do cliente marcou 756µs contra 100µs no
  servidor — 87% era transporte, não processamento.