# Constituição do ecossistema Pix

## Princípios fundamentais

### I. Especificações verificáveis

Toda mudança deve partir de uma especificação versionada no GitHub Spec Kit, com critérios
observáveis de aceite. Para requisitos do Banco Central, registrar documento oficial, versão,
publicação, vigência, URL, seção, requisito e impacto. Distinguir obrigação normativa, decisão
arquitetural, regra interna, simplificação educacional, simulação e hipótese.
Registrar lacunas e suspender a implementação que dependa de informação não confirmada.

### II. Autonomia dos domínios

Cada domínio deve identificar a autoridade sobre seus dados. Manter protocolos externos nos
adaptadores e os serviços financeiros independentes do Pix. Versionar contratos, identificar
o proprietário e testar a compatibilidade com os consumidores. Mudanças incompatíveis exigem
plano de migração. Justificar cada nova dependência, abstração ou implantação separada
pelo problema concreto que resolve.

### III. Integridade financeira e recuperação

Usar valores monetários exatos com escala explícita e sem ponto flutuante. Identificar uma
única autoridade lógica sobre saldo e lançamentos. Garantir atomicidade e durabilidade do
efeito financeiro e do registro que evita sua repetição. Distinguir idempotência técnica,
de negócio e financeira. Rejeitar reutilização de chave com conteúdo divergente.

Demonstrar efeito único sob concorrência, reentrega e reinício, sem depender exclusivamente
de locks distribuídos ou de entrega única. Separar estados da transação, da comunicação
e da operação financeira. Timeout deixa o resultado desconhecido. Consultar a autoridade e
conciliar quando necessário antes de repetir com segurança e com a mesma identidade.
Manter obrigações financeiras e do SPI sob responsabilidade do fluxo crítico.

### IV. Go idiomático e resiliência

Priorizar biblioteca padrão, composição, dependências explícitas e interfaces pequenas.
Tratar erros, propagar contexto e cancelamento, limitar concorrência e definir liberação de
recursos e desligamento ordenado. Para dependências externas, especificar prazos, saturação,
falhas parciais e recuperação. Limitar retentativas e demonstrar sua segurança.
Formatar com gofmt. Usar inglês no código e eventos, português brasileiro na documentação
própria e Conventional Commits no histórico.

### V. Evidência operacional

Definir sinais de falha, latência e resultado por etapa. Avaliar OpenTelemetry primeiro.
Correlacionar logs estruturados e traces sem dados sensíveis. Excluir identificadores
individuais das dimensões de métricas. Usar testes reproduzíveis, incluindo falhas e
concorrência quando aplicáveis. Validar atomicidade e isolamento com a persistência real.
Testes de carga devem registrar condições, vazão, percentis de latência, erros, saturação
e verificação final das invariantes financeiras.

## Segurança e confidencialidade

Tratar todo o workspace como público. Usar apenas dados sintéticos, fontes públicas e
conhecimento autorizado para divulgação. Aplicar privilégio mínimo, manter segredos fora do
workspace e utilizar bibliotecas criptográficas estabelecidas. Não acessar automaticamente,
copiar, traduzir ou vincular referências corporativas. Proibir o envio de conteúdo privado
a modelos remotos, MCP, serviços externos ou índices externos. Qualquer análise privada
automatizada exige autorização institucional e processamento integralmente local e isolado.

Antes do commit, revisar arquivos preparados, links, caminhos, instruções de IA, exemplos,
fixtures e logs. Verificar segredos e identificadores privados localmente. Bloquear a
publicação em caso de dúvida. A proteção deve funcionar independentemente do gitignore.

## Fluxo de trabalho e revisão

Estabelecer a Constitution por projeto. Para cada mudança, seguir Specify, Clarify, Plan,
Checklist, Tasks, Analyze, Implement e Converge. Registrar esclarecimentos, revisar a
qualidade dos requisitos e resolver conflitos críticos antes de implementar. Validar o
resultado com testes, revisão independente quando o risco justificar e evidência de aceite.
A conclusão de Converge por si só não comprova o funcionamento.

O GitHub Projects é a única fonte de verdade para histórias, tarefas, prioridades e
status. Criar, priorizar e acompanhar esses itens exclusivamente nas GitHub Issues e no
GitHub Project oficial da organização. O status, a prioridade e a fase mantidos no
Project prevalecem sobre listas locais, comentários informais e marcações em artefatos.
Quando o Spec Kit exigir `tasks.md`, derivar do item correspondente no GitHub apenas os
passos técnicos necessários à execução, com referência publicável à issue de origem.
As marcações locais indicam somente a execução desses passos; não constituem backlog.
Em caso de divergência, consultar o GitHub Project e corrigir o artefato derivado.

O Project deve manter, no mínimo, campos para `Status`, `Priority`, `Type` e `Phase`,
com views adequadas para backlog, execução e acompanhamento. Issues e pull requests
devem ser vinculadas ao Project quando representarem trabalho do ecossistema. Automação
pode sincronizar eventos do GitHub, mas não pode criar uma segunda fonte de verdade.

## Governança

A raiz mantém os princípios globais. A Constituição de cada projeto deve identificar a
versão global adotada e pode acrescentar regras locais sem enfraquecê-la. O pix-docs
mantém especificações sistêmicas e ADRs transversais. Cada repositório mantém suas escolhas
técnicas, ADRs e especificações locais, vinculando requisitos sistêmicos por ID e revisão
quando aplicável. Cada projeto deve funcionar isoladamente.

Verificar conformidade no plano e na revisão final. Em caso de conflito, corrigir o
artefato afetado ou propor emenda separada com justificativa, impacto, migração e aprovação
humana explícita. Registrar versão e data. Incrementar MAJOR para alterações incompatíveis,
MINOR para novas obrigações compatíveis e PATCH para esclarecimentos sem mudança de sentido.
Atualizar cada projeto explicitamente, preservando suas regras locais.

**Versão**: 1.1.0 | **Ratificação**: 2026-12-26 | **Última alteração**: 2026-12-26
