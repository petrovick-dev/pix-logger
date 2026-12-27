# Research: Biblioteca de logging para OpenSearch

## Decisão: destino injetável

**Rationale**: `gn-logger` aceita um output stream e um writer Firehose. Uma
interface própria permite testar sem rede e mantém o logger independente do
provedor.

**Alternativas consideradas**: acoplar a API diretamente ao AWS SDK; rejeitado
porque impede stdout/testes e espalha detalhes de transporte pelo consumidor.

## Decisão: worker assíncrono com fila limitada

**Rationale**: todos os métodos de log devem retornar rapidamente, mas a fila
precisa de limite para evitar crescimento ilimitado. Saturação deve produzir um
resultado e sinal operacional, não um bloqueio indefinido.

**Alternativas consideradas**: goroutine por evento; rejeitada por custo e
ausência de limite. Fila ilimitada; rejeitada por risco de exaustão de memória.

## Decisão: batching no transporte Firehose

**Rationale**: o comportamento de referência usa lotes de até 1000 registros e
envio periódico de 1 segundo. Esses valores serão defaults configuráveis; o
adaptador também respeitará limites de bytes e resposta parcial.

**Alternativas consideradas**: enviar cada evento individualmente; rejeitada
por custo de chamadas e incompatibilidade com o comportamento observado.

## Decisão: encerramento explícito com contexto

**Rationale**: o consumidor deve fechar o logger antes de terminar o processo.
`Close(ctx)` fornece uma janela limitada para drenar e torna timeout observável.

**Alternativas consideradas**: `runtime.SetFinalizer` ou `os.Exit`; rejeitadas
porque não garantem execução e escondem falhas.

## Decisão: sanitização por chave e valor registrado

**Rationale**: a referência mascara valores adicionados pelo consumidor e reduz
erros para campos estruturados. A versão Go deve escapar padrões e evitar
mutação global para ser segura entre instâncias.

**Alternativas consideradas**: remover todos os campos desconhecidos; rejeitada
porque destruiria contexto operacional útil.
