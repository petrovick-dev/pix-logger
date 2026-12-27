# Estado atual

Projeto iniciado para a Issue #3 do `petrovick-dev/pix-central`: biblioteca Go
compartilhada para emissão assíncrona de logs estruturados destinados ao
OpenSearch por Firehose ou por um stream local escolhido pelo consumidor.

A especificação ativa é `specs/001-opensearch-logger/spec.md`. A matriz de
compatibilidade foi confirmada por inspeção local autorizada de `gn-logger` e
do uso em `gn-pix`; nenhum código ou dado dessas referências foi copiado.

O núcleo assíncrono, os eventos estruturados, a sanitização, o transporte
`io.Writer`, o adaptador AWS Firehose e os testes de concorrência já estão
implementados. Pendências principais: concluir a marcação das tarefas, revisar
o contrato de retry/entrega parcial e executar a validação final de
confidencialidade antes de qualquer commit/publicação.
