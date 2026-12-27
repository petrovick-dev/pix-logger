# pix-logger

Biblioteca Go de logging estruturado e assíncrono para os projetos do
ecossistema Pix. O contrato foi derivado da Issue #3 e dos comportamentos
observados em `gn-logger`.

## Uso

```go
logger, err := pixlogger.New(pixlogger.Config{
    ProjectName: "synthetic-service",
    Version:     "1.0.0",
    Level:       pixlogger.InfoLevel,
})
if err != nil { return err }
defer logger.Close(context.Background())

logger.AddContext(pixlogger.Fields{"requestId": "synthetic-request"})
_ = logger.Info("request received", pixlogger.Fields{"status": 200})
```

As chamadas são assíncronas e retornam quando o evento é aceito na fila. O
consumidor deve chamar `Close(ctx)` antes de terminar o processo para drenar a
fila dentro do prazo. O projeto consumidor escolhe o destino: pode fornecer um
`io.Writer` local em `Config.Output` (stdout, arquivo, pipe ou stream próprio)
ou configurar `Config.Transport` com Firehose/outro adaptador. Se nenhum destino
for fornecido, a biblioteca usa stdout. O transporte Firehose pode ser criado com
`NewFirehoseTransport` usando um cliente AWS adaptado à interface mínima
`FirehoseClient`.

## Validação

```sh
gofmt -w *.go
go test ./...
go test -race ./...
```

Não use credenciais, endpoints reais ou dados pessoais nos exemplos e testes.

Os eventos seguem o formato flat do `gn-logger`: `level` numérico, `time`,
`name`, `version`, `msg` e os campos de contexto no nível raiz.
