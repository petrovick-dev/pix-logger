# Feature Specification: Biblioteca de logging para OpenSearch

**Feature Branch**: `001-opensearch-logger`

**Created**: 2026-12-27

**Status**: Draft

**Input**: User description: "Configurar um novo projeto para logar no OpenSearch - lib para GoLang. A biblioteca `pix-logger` deve ter o mesmo comportamento de `gn-logger` e ser usada pelos demais projetos."

**Origin**: [Issue #3](https://github.com/petrovick-dev/pix-central/issues/3)

## User Scenarios & Testing

### User Story 1 - Emitir log estruturado (Priority: P1)

Como um serviço Go do ecossistema Pix, quero emitir logs estruturados com nível,
mensagem e contexto para que a operação possa pesquisar e correlacionar eventos
no OpenSearch.

**Why this priority**: É o valor central da biblioteca e o pré-requisito para
substituir implementações específicas em cada projeto.

**Independent Test**: Um consumidor configura um destino de teste, emite um
evento com campos sintéticos e verifica que o evento serializado contém os
campos obrigatórios e o contexto fornecido.

**Acceptance Scenarios**:

1. **Given** um logger configurado, **When** o consumidor emite um evento em
   cada nível suportado, **Then** cada evento contém timestamp, nível, mensagem
   e campos estruturados pesquisáveis.
2. **Given** um contexto com identificadores de correlação sintéticos,
   **When** o consumidor emite um evento, **Then** os identificadores são
   preservados no evento sem depender de texto concatenado.
3. **Given** campos aninhados ou valores tipados, **When** o evento é emitido,
   **Then** a estrutura e os tipos são preservados na serialização.

### User Story 2 - Usar contexto e erros sem vazar dados (Priority: P1)

Como um consumidor da biblioteca, quero anexar contexto e erros de forma
consistente para diagnosticar falhas sem transformar segredos ou dados sensíveis
em campos de log.

**Why this priority**: Logs operacionais podem ampliar o impacto de um incidente
se carregarem credenciais, tokens ou dados pessoais.

**Independent Test**: Um teste emite erro, campos reservados e valores marcados
como sensíveis, e verifica o comportamento de sanitização e a ausência de
segredos no evento final.

**Acceptance Scenarios**:

1. **Given** um erro encadeado e campos adicionais, **When** o evento é emitido,
   **Then** a causa e os campos são representados de modo estruturado e útil.
2. **Given** um campo classificado como sensível, **When** o evento é
   serializado, **Then** seu valor não aparece em claro.
3. **Given** uma chave reservada do envelope, **When** o consumidor tenta
   sobrescrevê-la, **Then** a biblioteca aplica uma regra determinística sem
   corromper o envelope.

### User Story 3 - Operar sob falhas do OpenSearch (Priority: P1)

Como um serviço de alta vazão, quero que falhas e lentidão do destino de logs
sejam limitadas e observáveis para que o logging não derrube nem bloqueie
indefinidamente o fluxo principal.

**Why this priority**: O logger será compartilhado por todos os projetos e não
deve se tornar um ponto único de indisponibilidade.

**Independent Test**: Um destino de teste fica indisponível ou lento enquanto o
consumidor emite eventos; o teste verifica limite de espera, política de
descarte/buffer, retorno de erro e encerramento ordenado.

**Acceptance Scenarios**:

1. **Given** um destino indisponível, **When** o consumidor emite eventos,
   **Then** cada operação respeita o timeout configurado e o processo continua
   disponível.
2. **Given** saturação do buffer ou limite de concorrência, **When** novos
   eventos chegam, **Then** a política configurada é aplicada e o resultado é
   observável sem crescimento ilimitado de memória.
3. **Given** um logger em uso, **When** o consumidor solicita encerramento,
   **Then** novas entradas são rejeitadas de modo determinístico e as entradas
   aceitas têm oportunidade limitada de serem entregues.

### Edge Cases

- Configuração ausente, inválida ou incompleta deve falhar antes do uso ou
  produzir erro explícito, sem credenciais padrão.
- Mensagem vazia, evento sem campos, campos com valor `nil` e payload muito
  grande devem seguir regras documentadas e testáveis.
- Erros de serialização não devem gerar recursão de logging nem bloquear o
  encerramento.
- O logger não deve enviar evento antes de estar configurado nem depois de
  encerrado.
- Repetição de eventos após erro de transporte deve respeitar limite e não
  duplicar indefinidamente a carga.

## Requirements

### Functional Requirements

- **FR-001**: A biblioteca MUST expor uma API Go estável para criação do logger,
  emissão de eventos nos níveis `trace`, `debug`, `info`, `warn`, `error`,
  `critical` e `fatal`, anexação de campos e encerramento.
- **FR-002**: A biblioteca MUST produzir eventos JSON line-delimited com
  timestamp ISO, nível numérico compatível com Pino, `msg`, `name`, `version` e
  contexto no nível raiz, mantendo tipos e campos aninhados.
- **FR-003**: A biblioteca MUST aceitar contexto propagado entre chamadas e
  permitir correlação por identificadores não sensíveis.
- **FR-004**: A biblioteca MUST representar erros encadeados de forma
  estruturada, preservando uma mensagem segura para pesquisa operacional.
- **FR-005**: A biblioteca MUST aplicar sanitização determinística a campos
  sensíveis e impedir que segredos sejam enviados em claro.
- **FR-006**: A biblioteca MUST enviar eventos ao OpenSearch por um adaptador
  substituível e testável, com autenticação e transporte configuráveis.
- **FR-006a**: A biblioteca MUST permitir que o projeto consumidor escolha o
  destino: um transporte Firehose configurável por nome de stream, um transporte
  baseado em `io.Writer` para stdout/arquivo/pipe local, ou outro transporte que
  implemente o contrato; stdout será usado somente quando nenhum destino for
  fornecido.
- **FR-007**: A biblioteca MUST operar de forma assíncrona, impondo timeout,
  limites de fila/buffer e concorrência configuráveis, com política explícita
  para falha e saturação.
- **FR-007a**: O transporte Firehose MUST agrupar até 1000 registros por lote e
  executar o envio periódico com intervalo padrão de 1 segundo, ambos
  configuráveis.
- **FR-008**: A biblioteca MUST permitir encerramento ordenado com prazo
  limitado; o consumidor MUST fechar o logger/stream antes de encerrar o
  processo para dar oportunidade de entrega aos eventos aceitos, e novos
  eventos devem ser rejeitados após o encerramento.
- **FR-009**: A biblioteca MUST expor sinais operacionais para erros de
  serialização, transporte, descarte, fila e latência, sem incluir
  identificadores individuais em dimensões de métricas.
- **FR-010**: A biblioteca MUST ser utilizável sem acesso a OpenSearch em testes
  unitários e de contrato, por meio de destino substituível.
- **FR-011**: A biblioteca MUST documentar o contrato público e exemplos de uso
  com dados sintéticos.
- **FR-012**: A compatibilidade comportamental com `gn-logger` MUST ser validada
  por uma matriz pública de comportamentos, sem copiar código ou dados privados.
- **FR-013**: A biblioteca MUST permitir contexto acumulável e sua limpeza,
  incluindo atributos padrão do ambiente e do projeto.
- **FR-014**: A biblioteca MUST permitir serializadores para erro, requisição e
  resposta, preservando uma representação segura e estruturada.

## Key Entities

- **Logger Configuration**: Opções imutáveis de destino, autenticação,
  timeout, limites, níveis e sanitização.
- **Log Event**: Envelope estruturado com timestamp, nível, mensagem, contexto,
  erro seguro e metadados operacionais.
- **Log Context**: Conjunto de campos propagáveis e de correlação, separado dos
  campos reservados do envelope.
- **Delivery Result**: Resultado observável da aceitação, descarte, falha ou
  entrega de um evento.

## Success Criteria

### Measurable Outcomes

- **SC-001**: Os testes de contrato cobrem 100% dos níveis, campos obrigatórios,
  regras de contexto, sanitização, falhas de transporte e encerramento definidos
  na especificação.
- **SC-002**: Em teste reproduzível de destino indisponível, nenhuma chamada do
  consumidor espera além do timeout configurado e não há crescimento ilimitado
  do buffer.
- **SC-003**: Em teste de carga documentado, a biblioteca mantém a vazão e os
  percentis de latência definidos no plano sem perda silenciosa: todo descarte e
  falha possui sinal operacional correspondente.
- **SC-004**: Um novo projeto Go consegue configurar e emitir um evento sintético
  seguindo somente a documentação pública e os testes locais.
- **SC-005**: A matriz de compatibilidade comportamental não possui divergências
  não justificadas em relação ao comportamento autorizado de `gn-logger`.

## Assumptions

- A biblioteca será distribuída como módulo Go independente e consumida por
  serviços Go do ecossistema Pix.
- OpenSearch é o destino de produção, mas o contrato público separa a API de
  logging do mecanismo de transporte.
- Valores de autenticação e endpoints reais ficam fora do repositório e são
  fornecidos em runtime.
- O comportamento de `gn-logger` foi analisado por referência local autorizada;
  caminhos corporativos, código e dados não serão incorporados ao projeto.
- A primeira versão não promete compatibilidade binária com uma API Node.js.

## Decisões registradas

- A biblioteca será sempre assíncrona.
- O consumidor deve fechar o stream/logger antes de finalizar o processo Go e a
  máquina; o fechamento terá prazo limitado e será parte do contrato público.
- O destino deve poder ser Firehose ou um output stream alternativo.

## Matriz de compatibilidade confirmada

| Comportamento | Contrato `pix-logger` |
| --- | --- |
| Níveis | `trace`, `debug`, `info`, `warn`, `error`, `critical`, `fatal` |
| Metadados | projeto, versão, ambiente e timestamp ISO/RFC3339 |
| Contexto | adicionar e limpar campos estruturados |
| Destino | stdout/`io.Writer` ou Firehose |
| Escolha do destino | feita pelo projeto consumidor na configuração |
| Firehose | lote padrão de 1000 e intervalo padrão de 1s |
| Shutdown | `Close(ctx)` explícito antes do processo terminar |
| Erros | serialização estruturada e mascaramento de dados sensíveis |
