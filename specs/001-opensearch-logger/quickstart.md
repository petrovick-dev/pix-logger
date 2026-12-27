# Quickstart de validação

## Pré-requisitos

- Go 1.27.1 ou compatível.
- Nenhum acesso a OpenSearch ou AWS é necessário para os testes unitários.

## Validação local

```sh
gofmt -w *.go
go test ./...
```

## Cenário de stream

1. Criar um `Logger` com um `bytes.Buffer` ou writer fake.
2. Emitir `Info` com campos sintéticos e `AddContext`.
3. Chamar `Close(ctx)`.
4. Verificar linhas JSON com timestamp, nível, projeto, versão e contexto.

## Cenário de Firehose

1. Criar um cliente Firehose fake.
2. Configurar lote de teste e intervalo curto.
3. Emitir eventos suficientes para disparar lote e intervalo.
4. Chamar `Close(ctx)` e confirmar lotes entregues, falhas limitadas e nenhum
   evento aceito perdido sem sinal.

## Cenário de falha

1. Usar um destino que falha ou bloqueia.
2. Emitir eventos até a fila atingir a capacidade.
3. Confirmar que o produtor não bloqueia indefinidamente, que descartes são
   contados e que `Close(ctx)` respeita o prazo.
