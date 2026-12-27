# Contrato público provisório

O módulo expõe um construtor `New`, um tipo `Logger`, métodos de nível
(`Trace`, `Debug`, `Info`, `Warn`, `Error`, `Critical`, `Fatal`), `AddContext`,
`ClearContext`, `AddSensitiveData` e `Close(context.Context)`.

Cada método de nível recebe uma mensagem e campos estruturados opcionais. A
emissão é assíncrona: o retorno indica aceitação na fila, descarte ou erro de
serialização/configuração; não significa que o destino já confirmou a entrega.

O projeto consumidor escolhe o destino na configuração. O transporte Firehose
recebe um cliente injetável com operação de lote; um destino local recebe um
`io.Writer` (stdout, arquivo, pipe ou stream próprio). Os dois destinos são
adaptadores e podem ser substituídos por fakes nos testes.

O consumidor deve chamar `Close(ctx)` durante o shutdown e tratar o erro ou
resultado retornado antes de finalizar o processo.
