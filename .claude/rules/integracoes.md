---
paths:
  - "Backend/microservices/api.integrations/**"
  - "Frontend/src/**/*ntegration*"
  - "Frontend/src/components/integrations/**"
  - "Frontend/src/services/integrations/**"
  - "Documentos/Planejamento/Modulo_9_Integracoes/**"
---

# Integrações

### Integrações (`api.integrations`, porta 4007)

> **Status: PAUSADO desde 2026-10-01.** O módulo de Integrações é onde o sistema conversa com serviços externos (hoje, a Loja Integrada). O backlog da Fase 2 (EPIC INT-1) está congelado aqui e pode ser retomado depois. O acesso a qualquer banco legado de cliente é feito por uma **aplicação separada**, fora deste sistema: não faz parte do desenho do Lumini Hub e não deve ser evoluído aqui. Os detalhes e as notas de desenho preservadas estão em `Documentos/Planejamento/Modulo_9_Integracoes/`.

**A Fase 1 está implementada** (ver `Documentos/Planejamento/Modulo_9_Integracoes/tasks_integrations.md`): o esqueleto do módulo, domínio/repositories/UoW no Postgres, o `ConfigService`, handlers/rotas (`/settings`, `/sync-logs/filter`, `/webhook-events/filter`, `/webhooks/loja-integrada`), o proxy no gateway, a entrada no `run_services.bat` e a tela Configurações → Integrações do frontend. O módulo mantém a sua própria persistência em PostgreSQL: `SyncLog`, `ProductMapping`, `WebhookEvent` e `IntegrationConfig` (chaves de API e demais configurações, mantidas em cache na memória, sem releitura a cada requisição).

**A camada do banco legado foi removida** (INT-002, 2026-10-30): o `api.integrations` não lê mais nenhum SQL Server (sem `internal/legacy`, sem rotas `/legacy/*`, sem `database.InitSQLServerDB` nem variáveis `MSSQL_*`). As chaves `codlocarm_oficial`, `codlocarm_reserva` e `codemp` continuam em `integration_configs` e na API de configurações, mas a tela deixou de editá-las (eram escolhidas em seletores alimentados pelo legado); decida o destino delas quando a Fase 2 for retomada.

**Fase 2 (ainda não implementada)**: o cliente HTTP da Loja Integrada (produtos/pedidos) e o processamento dos `WebhookEvent` recebidos. Bloqueada por chaves de API da Loja Integrada e por decisões pendentes do cliente (detalhes em `Documentos/Planejamento/Modulo_9_Integracoes/plano_integrations.md`).
