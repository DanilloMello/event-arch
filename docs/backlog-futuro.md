# Backlog de evolução

Lista do que foi deixado para depois, para não esquecermos. Cada item tem o motivo de ter ficado de fora e o gatilho que indica a hora de retomar. Quando um item for feito, ele sai desta lista e vira um ADR ou uma entrada em `arquitetura.html`.

## Funcionalidades

| # | Item | Por que ficou para depois | Quando retomar |
|---|---|---|---|
| DT-01 | Validação linha a linha das cargas, com quarentena das linhas inválidas | Já há muita coisa no núcleo. Hoje a Integração só valida a estrutura do arquivo e rejeita o arquivo inteiro se for inválida | Depois da carga funcionando de ponta a ponta |
| DT-02 | Falha por validação de verdade | Hoje o `cd_retorno` decide sozinho se o enabler responde sucesso ou falha | Junto com o DT-01 |
| DT-03 | Webhook como entrada externa (por exemplo, o Fundo avisando o resultado de um pagamento) | Para ampliar o conhecimento, mas não é parte do núcleo | Depois do núcleo |
| DT-04 | Nova tentativa de uma etapa que falhou (automática ou por ação do usuário) | Hoje o contrato fica no estado de falha e pronto | Depois dos estados básicos |
| DT-05 | Retomada de uma carga que falhou no meio | Hoje não há política definida | Depois da carga básica e antes do teste de 2 GB |
| DT-06 | Regras de negócio reais (valor, juros, parcelas) | Hoje os enablers só devolvem texto fictício | Se quisermos aprofundar a complexidade do domínio |
| DT-07 | Encerramento de nós do catálogo | Não foi discutido além do cadastro | Depois do cadastro e da herança estarem estáveis |
| DT-20 | Salvar cenários de teste com nome para reutilizar | Hoje o usuário monta o cenário na hora de solicitar | Se montar o mesmo cenário muitas vezes ficar repetitivo |
| DT-21 | Fluxos com ramificações (decisão por resultado) e etapas em paralelo | Hoje o fluxo é linear, para não virar um motor de BPMN | Depois do motor linear estável |

## Dados e desempenho

| # | Item | Por que ficou para depois | Quando retomar |
|---|---|---|---|
| DT-08 | Snapshots no Event Store | Poucos eventos por stream hoje. Você planeja aumentar essa quantidade no futuro | Quando houver streams grandes, com métricas para decidir onde compensa |
| DT-09 | Arquivamento frio e quente do histórico de eventos | Ideia inicial da timeline do contrato | Depois do Event Store estável |
| DT-10 | Teste de carga com arquivos de 2 GB | Os cenários iniciais são menores (por exemplo, 100 mil contratos) | Depois da observabilidade. Exige leitura em fluxo, tamanho do chunk configurável e provavelmente processamento particionado no Spring Batch |
| DT-11 | Cache de configuração no Redis | Reler o catálogo do Event Store é barato com 30 nós | Só se as métricas mostrarem um gargalo |
| DT-12 | Gerador de arquivos de teste em Go (pequenos e grandes) | Será preciso para os cenários de carga | Junto com a carga por arquivo |

## Qualidade e operação

| # | Item | Por que ficou para depois | Quando retomar |
|---|---|---|---|
| DT-13 | Observabilidade (métricas, traces e logs) | Combinado desde o início, depois do núcleo | Depois do núcleo e antes do DT-10 |
| DT-14 | RAG | Combinado desde o início, depois do núcleo | Depois do núcleo |
| DT-15 | Detalhes de segurança do BFF (autenticação e autorização) | O BFF só tem `/health` por enquanto | Quando o BFF começar a ter rotas |

## Nuvem e portfólio

| # | Item | Por que ficou para depois | Quando retomar |
|---|---|---|---|
| DT-16 | Laboratório de IAM na AWS real, com S3 e SQS, fora do sistema. Inclui o acesso que o DT-22 vai precisar: o CI publicando no ECR e o Terraform usando estado em S3, sem chave fixa | Estudo paralelo, não bloqueia nada | Quando quiser (abrir a conta só nessa hora, por causa do prazo dos créditos) |
| DT-17 | Certificações AWS | Depois do projeto de teste | Depois do núcleo |
| DT-18 | Versão do projeto com serviços reais da AWS, em repositório separado (por exemplo, EventBridge e Step Functions no lugar de Kafka e Spring Batch), e comparação do nosso motor de fluxos com motores prontos (Temporal, Camunda, Conductor) | Para o portfólio, com comparação de trade-offs. Nenhum desses motores resolve a herança pela hierarquia, que continua no catálogo | Depois das certificações, mantendo adaptadores finos e um ADR de alternativas consideradas |
| DT-19 | Experimento com EKS, como destino do fluxo de produção do DT-22 | O kind já cobre o Kubernetes e o EKS custa dinheiro | Depois do DT-22 funcionando no kind, só com orçamento definido e o Terraform destruindo tudo ao final |
| DT-22 | Migração do provisionamento local para o fluxo de produção, em etapas: registry de imagens no lugar do `kind load` (começando por um registry local), pipeline de build e publicação por CI com tag pelo hash do commit, estado remoto do Terraform com lock e ambientes separados, pipeline de infra com `plan` na revisão e `apply` após aprovação, deploy das aplicações por GitOps (Argo CD ou Flux) separado da infraestrutura e segredos fora do código | Hoje o `up.sh` com `kind load` e estado local serve ao estudo, mas é um cenário não produtivo. Aprender o fluxo real evita ficar preso a ele | Depois da fase 0 estável e do núcleo. Começar pelo registry local e pelo pipeline de build, que não custam nada. ECR e estado em S3 só junto com o DT-16 ou o DT-19, quando houver conta e orçamento |

## Validações técnicas cedo (spikes)

Não são "para depois", mas precisam acontecer antes de depender do que ainda não foi testado.

| # | Item | O que verificar |
|---|---|---|
| SP-02 | Arquivo grande no emulador | O estado fica em memória, então confirmar o consumo ao receber um arquivo de, por exemplo, 500 MB |
| SP-03 | Debezium no kind | Postgres com `wal_level=logical`, Kafka Connect e publicação do outbox |
| SP-04 | Schema Registry no kind | Avro entre Go e Kotlin |

## Decisões ainda em aberto

| # | Decisão |
|---|---|
| OP-01 | Confirmar os nomes propostos dos eventos do contrato (`enablers-simulados.md`) e das mensagens da Integração |
| OP-02 | Nomes dos tópicos do Kafka (proposta no ADR 006) |
| OP-03 | Como manter o registro de etapas igual na API (Go) e no motor (Kotlin) |
