# Implementation Plan: Biblioteca de logging para OpenSearch

**Branch**: `001-opensearch-logger` | **Date**: 2026-12-27 | **Spec**: [spec.md](./spec.md)

## Summary

Criar o módulo Go `pix-logger` como biblioteca de logs estruturados compatível
com os comportamentos observados em `gn-logger`. O logger aceitará contexto e
níveis operacionais, serializará eventos JSON e os entregará sempre de forma
assíncrona. A entrega será desacoplada por uma interface de destino, com um
writer de stream para stdout/arquivos/testes e um adaptador Firehose para lotes.
`Close(ctx)` interromperá a aceitação, drenará o que for possível dentro do
prazo e retornará o resultado operacional.

## Technical Context

**Language/Version**: Go 1.27.1

**Primary Dependencies**: Biblioteca padrão; AWS SDK for Go v2 Firehose somente
no adaptador Firehose

**Storage**: N/A; fila limitada em memória

**Testing**: `go test ./...`, testes de contrato com destinos fake e teste de
concorrência/encerramento; benchmark documentado

**Target Platform**: Linux server e outros ambientes suportados por Go

**Project Type**: library

**Performance Goals**: emissão não bloqueante no caminho do consumidor; lote
padrão de 1000 registros e intervalo padrão de 1 segundo; limites e resultados
observáveis em teste de carga

**Constraints**: sem goroutine ou fila ilimitada; `Close(ctx)` obrigatório para
drenagem; nenhum segredo em logs; API pública sem dependência de OpenSearch
direta

**Scale/Scope**: biblioteca reutilizável pelos projetos Go do ecossistema Pix;
primeira versão cobre níveis, contexto, serialização, sanitização, writer e
Firehose

## Constitution Check

*GATE: Must pass before Phase 0 research and after Phase 1 design.*

- **I. Especificações verificáveis**: PASS — requisitos e cenários estão
  versionados e vinculados à Issue #3.
- **II. Autonomia dos domínios**: PASS — o transporte é um adaptador e o
  contrato do logger não depende de um serviço Pix específico.
- **III. Integridade financeira e recuperação**: N/A — a biblioteca não mantém
  saldo, lançamentos ou autoridade financeira.
- **IV. Go idiomático e resiliência**: PASS — interfaces pequenas, contexto,
  limites de fila, erros explícitos e encerramento ordenado.
- **V. Evidência operacional**: PASS — eventos estruturados, sinais de falha e
  testes de saturação/latência planejados.
- **Confidencialidade**: PASS — apenas dados sintéticos e contratos derivados;
  referências locais não serão copiadas.

## Research Summary

- O comportamento de referência usa níveis `trace` a `fatal`, contexto
  acumulável, atributos padrão, serialização de erros/requisições/respostas e
  mascaramento.
- O transporte de referência usa stdout ou Firehose, agrupa registros e exige
  fechamento durante o shutdown.
- A implementação Go corrigirá limitações observadas no transporte de referência:
  fila limitada, backpressure explícito, uma única rotina de envio, retry com
  limite e `Close(ctx)` determinístico.

## Project Structure

```text
pix-logger/
├── go.mod
├── doc.go
├── logger.go
├── logger_test.go
├── event.go
├── event_test.go
├── sanitize.go
├── sanitize_test.go
├── transport.go
├── writer_transport.go
├── writer_transport_test.go
├── firehose_transport.go
├── firehose_transport_test.go
├── internal/testsupport/
│   └── transport.go
├── README.md
└── specs/001-opensearch-logger/
```

**Structure Decision**: módulo único de biblioteca na raiz do projeto; cada
transporte implementa a interface interna de entrega, e os testes usam fakes
sem rede. A dependência AWS fica isolada no arquivo do adaptador Firehose.

## Complexity Tracking

Nenhuma violação da Constituição exige justificativa.
