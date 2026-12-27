# Tasks: Biblioteca de logging para OpenSearch

**Input**: Design documents from `specs/001-opensearch-logger/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/

## Phase 1: Setup

- [x] T001 Inicializar `go.mod` do módulo `github.com/petrovick-dev/pix-logger` e dependências do adaptador Firehose
- [x] T002 [P] Criar `doc.go`, `.gitignore` e README.md com escopo público e uso sintético
- [x] T003 [P] Criar a matriz de compatibilidade e quickstart em `specs/001-opensearch-logger/`

## Phase 2: Foundational

- [x] T004 Definir níveis, erros, opções e interfaces de transporte em `transport.go` e `event.go`
- [x] T005 [P] Implementar o modelo `LogEvent` e serialização JSON line-delimited em `event.go`
- [x] T006 [P] Implementar sanitização sem mutação global em `sanitize.go`
- [x] T007 Implementar fila limitada, worker assíncrono, aceitação e `Close(ctx)` em `logger.go`
- [x] T008 [P] Criar fakes de transporte nos testes de `logger.go` e `firehose_transport.go`

## Phase 3: User Story 1 — Emitir log estruturado (P1)

**Goal**: emitir eventos com níveis, metadados, contexto e tipos preservados.

- [x] T009 [P] [US1] Testar níveis, filtro por nível e metadados obrigatórios em `logger_test.go`
- [x] T010 [P] [US1] Testar contexto acumulável, limpeza e campos aninhados em `event_test.go`
- [x] T011 [US1] Implementar API de níveis e construção de eventos em `logger.go` (depende de T004–T007)
- [x] T012 [US1] Implementar atributos padrão de projeto, versão e ambiente em `event.go`

## Phase 4: User Story 2 — Contexto, erros e sanitização (P1)

**Goal**: representar erros e campos sensíveis de forma segura e estruturada.

- [x] T013 [P] [US2] Testar erro encadeado, serializadores e campos reservados em `event_test.go`
- [x] T014 [P] [US2] Testar mascaramento de strings, números e caracteres especiais em `sanitize_test.go`
- [x] T015 [US2] Implementar `AddSensitiveData`, serializadores e representação segura de erro em `sanitize.go` e `event.go`
- [x] T016 [US2] Garantir que os campos reservados não possam corromper o envelope em `event.go`

## Phase 5: User Story 3 — Operar sob falhas do destino (P1)

**Goal**: entregar de forma assíncrona em stream ou Firehose e encerrar de forma determinística.

- [x] T017 [P] [US3] Testar `io.Writer`, entrega em lote e `Close(ctx)` em `writer_transport_test.go`
- [x] T018 [P] [US3] Testar cliente fake Firehose, divisão de lote e falha em `firehose_transport_test.go`
- [x] T019 [US3] Implementar transporte assíncrono de stream em `writer_transport.go`
- [x] T020 Implementar adaptador Firehose com lotes de até 1000 registros e intervalo default de 1s em `firehose_transport.go`
- [x] T021 [US3] Integrar política de retry, descarte, latência e contadores operacionais no worker em `logger.go`
- [x] T022 [US3] Testar saturação, concorrência, cancelamento e ausência de goroutine vazada em `logger_test.go`

## Phase 6: Polish & Cross-Cutting Concerns

- [x] T023 [P] Documentar API, shutdown e exemplos Firehose/stream sintéticos em `README.md`
- [x] T024 [P] Adicionar benchmark de emissão e entrega em `logger_test.go`
- [x] T025 Rodar `gofmt`, `go vet ./...`, `go test -race ./...` e `go test ./...`
- [x] T026 Executar a validação descrita em `specs/001-opensearch-logger/quickstart.md`
- [x] T027 Revisar a matriz de compatibilidade e atualizar `.ai/current-state.md` com fatos duráveis

## Dependencies & Execution Order

- Setup → Foundational → User Stories → Polish.
- US1 e US2 dependem da fundação; US3 depende da fila, eventos e interfaces.
- T009/T010/T013/T014/T017/T018/T022 devem ser escritos antes da implementação correspondente e falhar inicialmente.
- T019 e T020 podem ser desenvolvidos em paralelo após T004–T008; T021 depende de ambos.

## Implementation Strategy

1. Entregar o MVP com eventos estruturados e writer fake/stream.
2. Adicionar sanitização e serializadores compatíveis.
3. Adicionar Firehose, retries limitados e validação de shutdown.
4. Executar testes de concorrência, race detector, benchmark e quickstart.
