# Data Model: Biblioteca de logging para OpenSearch

## LoggerConfig

Configuração imutável usada na criação do logger.

- `ProjectName`: obrigatório; identifica o serviço em cada evento.
- `Version`: obrigatório; versão do serviço.
- `Level`: nível mínimo aceito.
- `DefaultFields`: campos estruturados aplicados a todos os eventos.
- `Output`: destino de stream alternativo; stdout é o default.
- `QueueCapacity`: capacidade finita da fila assíncrona.
- `BatchSize`: máximo de eventos por lote.
- `FlushInterval`: intervalo máximo entre lotes.
- `CloseTimeout`: limite recomendado para o shutdown.

## LogEvent

Envelope serializado como JSON line-delimited.

- `time`: timestamp UTC em RFC3339Nano.
- `level`: nível numérico compatível com Pino (`trace` 10, `debug` 20,
  `info` 30, `warn` 40, `error` 50, `critical` 55, `fatal` 60).
- `name`: nome do projeto.
- `version`: versão do projeto.
- Campos de contexto e payload ficam no nível raiz, como no Pino.
- `msg`: mensagem textual do evento.
- `error`: representação segura quando houver erro.

## Delivery

Resultado operacional da fila e do transporte.

- `accepted`: evento aceito na fila.
- `dropped`: evento rejeitado por fila cheia ou encerramento.
- `failed`: lote que falhou após a política de retry.
- `delivered`: registros confirmados pelo destino.

## Invariantes

- A fila nunca excede `QueueCapacity`.
- Depois de `Close` iniciar, nenhum evento novo é aceito.
- Um evento aceito é entregue no máximo uma vez pelo worker; reenvio ocorre
  somente para registros explicitamente não confirmados pelo destino.
- Valores registrados como sensíveis nunca aparecem sem mascaramento.
