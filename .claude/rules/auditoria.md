---
paths:
  - "Backend/common/middlewares/logger*.go"
  - "Backend/common/middlewares/audit_changes.go"
  - "Backend/**/handlers/**"
  - "Backend/**/routes/**"
  - "Backend/microservices/api.auth/internal/**/audit*"
  - "Frontend/src/**/audit/**"
  - "Frontend/src/types/audit.ts"
---

# Auditoria

**Auditoria** (CFG-037, 2026-10-31): o `middlewares.LoggerMiddleware` (`common/middlewares/logger.go`), registrado no `api.auth`, no `api.core` e no `api.integrations`, grava em `system_logs` (`database.SystemLog`, migrada pelo `api.auth`, sem soft delete e sem FK em `user_id`) toda requisição de escrita que terminou com status abaixo de 400: `action` = método + **modelo** da rota (`PUT /api/users/:id`, nunca o ID nem a query), `entity_type` = primeiro trecho depois de `/api/`, `entity_id` = `:id`, mais status, latência, user agent e `username` em `details`, e **o que mudou** (`audit_changes.go`): numa criação o objeto criado (`after`, a `data` da própria resposta da API), numa exclusão o objeto excluído (`before`) e numa alteração só os campos que mudaram (`changes`: `de`/`para`, e `adicionados`/`removidos` em listas de objetos com `id`, como as permissões de um usuário). O "antes" vem de um GET interno no mesmo recurso (ou no recurso pai, em `/users/:id/permissions`), feito pelo middleware com a sessão de quem pediu antes de a alteração rodar: sem GET equivalente ou sem a permissão `*.view`, a alteração fica só com o depois. Por isso o `LoggerMiddleware(db, router)` recebe o roteador, e os GET `/:id` precisam devolver o mesmo DTO que o PUT devolve. Troca de senha, certificado, logo e `/integrations/settings` não guardam conteúdo, e campos com `password`, `token`, `secret`, `hash`, `api_key` ou `certificate_file` no nome saem como `***`; conteúdo acima de 32 KB guarda só a lista de campos. Ficam de fora GET, as buscas `POST .../filter` (são leituras), `/api/auth/*` (sessão) e os webhooks; o corpo da requisição nunca é gravado. A leitura é só no `api.auth` (`POST /audit-logs/filter` e `GET /audit-logs/entity-types`, ambas com `audit.view`; tela Configurações → Auditoria): o que usuários do Perfil `DEVELOP` fizeram só aparece para o próprio DEVELOP, filtrado no SQL como em `GET /users`. Rota nova de escrita já é auditada sozinha; para auditar mais, mexa no middleware, não no handler.
