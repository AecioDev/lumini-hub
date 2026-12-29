# GEMINI.md — Regras do Lumini Hub (Antigravity)

> **Manutenção deste arquivo (regra obrigatória):** sempre que houver mudança em arquitetura, convenções, comandos, regras de negócio globais, schema/versionamento ou fluxo de trabalho, atualize este `GEMINI.md` na mesma passada (mantendo-o alinhado com o `CLAUDE.md`). Mantenha-o **estritamente abaixo de 24.000 bytes** (limite por arquivo de regra do Antigravity). Detalhes extensos ficam no `CLAUDE.md` e, por área, em `.claude/rules/*.md`.

## Visão geral

O **Lumini Hub** é um sistema ERP **novo, feito do zero** (não é migração nem reescrita). Backend em microsserviços Go (`Backend/`) e frontend em Vite + React 18 + TypeScript + Ant Design v5 (`Frontend/`). O acesso a qualquer banco legado de cliente é feito por uma aplicação separada, fora deste sistema.

Comunicação e documentação sempre em **português**.

---

## Comandos

### Backend (`Backend/`)
```powershell
.\run_services.bat   # compila em Backend/bin/ (nomes fixos) e sobe api.gateway (4000), api.auth (4001), api.core (4002), api.integrations (4007)
go build work        # compila todos os módulos do Go Workspace
go test work         # roda testes (testes Postgres pulam se TEST_DATABASE_URL não estiver definida)
```
- O `run_services.bat` compila cada serviço em `Backend/bin/api.*.exe` e só abre as janelas se todos compilarem (com serviço aberto, avisa e para; `run_services.bat compilar` só compila). Usa `go build main.go`, a mesma regra do `go run main.go`: compila **apenas o `main.go`**: tudo o que ele usa deve estar nele ou em pacote importado, **nunca** em outro arquivo solto do `package main` (protegido em `api.auth` por `TestMainCompilaSozinho`).
- **Swagger** (rodar em `Backend/microservices/api.gateway/` após criar/alterar handlers):
```powershell
swag init -g main.go -d ./,../../common,../api.auth,../api.core --parseDependency
```

### Frontend (`Frontend/`)
```powershell
pnpm install
pnpm dev      # http://localhost:3000 (porta fixa no vite.config.ts para bater com o CORS do gateway)
pnpm build    # tsc -b && vite build
pnpm lint     # eslint .
```
- Exige `Frontend/.env.local` com `VITE_API_URL=http://localhost:4000/api` (gateway). Não há test runner configurado no frontend.
- **Login local:** usuário `admin` e senha definida em `BOOTSTRAP_ADMIN_PASSWORD` (8–72 chars) no primeiro boot de banco vazio; remova a variável depois.

---

## Arquitetura do backend (`Backend/go.work`)

- **`common/`**: `config`, `database` (GORM/Postgres), `dbversion` (versão e migrações SQL), `middlewares` (JWT, RBAC, `LoggerMiddleware`, `ServiceAuthMiddleware`, `RateLimitByIP`), `mail` (SMTP + templates `go:embed`), `internalmail`, `repository` (`Repository[T]`/`GormRepository[T]`), `utils` (JWT, bcrypt, `response.go`, paginação, RBAC, `service_token`), `pkcs12` (leitura do certificado A1 em DER e BER), `testutil`.
- **`microservices/api.gateway` (4000)**: única porta de entrada, proxy reverso via `router.NoRoute` e **único** lugar com CORS configurado.
- **`microservices/api.auth` (4001)**: login/refresh (cookies HTTP-only), usuários, perfis (`Role`), permissões, menu dinâmico, favoritos, recuperação de senha/convites, notificações e leitura da auditoria.
- **`microservices/api.core` (4002)**: empresas (multiempresa matriz/filial, config fiscal, certificado A1, logo), e-mail SMTP (sistema e por empresa), clientes, fornecedores, endereços, contatos, documentos.
- **`microservices/api.integrations` (4007)**: integrações externas (Loja Integrada). **PAUSADO desde 2026-10-01** — Fase 1 está no código (camada SQL Server legado já removida em `INT-002`); Fase 2 congelada.

Serviços compartilham o mesmo Postgres físico por enquanto, mas **nunca fazem join entre tabelas de outros serviços** (dados cruzam como ID simples + struct local simplificada, ex.: `ApiUser`).

---

## Padrões obrigatórios do backend

1. **Respostas padronizadas:** todo handler usa `utils.SuccessResponse` / `utils.ErrorResponse` / `utils.ValidationErrorResponse`. **Nunca** monte `gin.H` à mão.
   - Em **500**, `ErrorResponse` grava o erro no log e nunca devolve o texto cru ao cliente.
   - Em qualquer status, texto de erro de banco (`SQLSTATE`, falha de conexão) é trocado por `"Não foi possível concluir a operação."` e o original vai só ao log. Valide tamanho, duplicidade e formato **antes** do banco.
   - Em validação, passe o **próprio `err`** (não `err.Error()`) para `utils.ValidationErrorResponse(c, "Dados inválidos", err)`.
2. **Repository & Unit of Work:** repositories estendem `commonrepo.Repository[T]` (sobrescrever `FindByID` para `Preload`). Services **nunca** tocam em repository ou `*gorm.DB` diretamente para escrita: toda escrita passa por `s.uow.Execute(func(uow repository.UnitOfWork) error { ... })`. Exceção pontual de leitura só com comentário justificando (ex.: `CompanyService.GetCompanies`).
3. **Buscas (`POST .../filter`):** consultas complexas ou paginadas são `POST` terminando em `/filter` (DTO com `page_no`, `page_size`, `order_by_column`, `is_asc`) e passam por `utils.Paginate` (página de no máximo 100, `utils.MaxPageSize`; zero ou negativo vira 10).
4. **Defesa contra SQL Injection:** todo valor vai como parâmetro (`?`). Nunca concatene ou use `fmt.Sprintf` com dado do usuário em `Where`/`Raw`/`Exec`/`Order`/`Joins`. Ordenação passa **somente** por `utils.Paginate` (aceita apenas colunas reais não marcadas com `json:"-"`, cai em `id desc` caso contrário).
5. **Tamanho dos campos:** todo campo de texto `gorm:"size:N"` exige `max=N` no `binding` (criar/editar) e mesmo `max` no schema Zod. Inclua toda entidade nova no `request_size_test.go` do serviço (`testutil.AssertRequestMaxMatchesColumnSize`). Senhas sempre têm `max=72` (limite bcrypt).
6. **CORS e rotas:** CORS **somente** em `api.gateway/main.go`. Prefixo de rota novo precisa ser registrado no microsserviço **e** no `router.NoRoute` do gateway (sem colidir com `/swagger/*any`).
7. **RBAC híbrido em 2 níveis (`common/utils/rbac.go`):**
   - `Role` é preset; `RequirePermission` confere `user_permissions` direto do usuário.
   - `DEVELOP`: bypass total e vê menu inteiro.
   - `ADMIN`: bypass em tudo, **exceto** escrita no catálogo de permissões (`admin.create_permissions` e `permissions.*` exceto `permissions.view`). Perfis (`roles.*`) pertencem ao `ADMIN`.
   - `DEVELOP` e seus usuários são **invisíveis** para não-DEVELOP (filtro SQL nas listagens + `404` direto, nunca `403`). Use `requesterRole string` (via `utils.RoleFromGinContext(c)`), nunca `isAdmin bool`. `GET /users/names?ids=` (só logado) devolve apenas `id`, `name` e `deleted`; DEVELOP vira "Suporte do sistema" para os outros.
   - Mantenha backend (`RequirePermission`, `FilterMenuTreeForUser`) e frontend (`hasPermission`) em sincronia.
8. **Sessão e login:** `AuthMiddleware` valida o JWT e **confere no banco a cada requisição** se o usuário existe e está ativo (`users.is_active`, sem `deleted_at`). `/auth/login` responde sempre `"usuário ou senha inválidos"` (inexistente/senha errada; `"inativo"` só para quem acertou a senha) e tem limite de 20 tentativas/15 min por IP.
9. **Auditoria (`system_logs`):** `middlewares.LoggerMiddleware(db, router)` registra escritas com status `< 400` (ignora GET, `POST .../filter`, `/api/auth/*`, `/api/notifications/*`, webhooks). Exceção: `middlewares.AuthAuditor` grava `LOGIN`, `LOGIN_FAILED` (`details.reason`) e `LOGOUT` (`entity_type` `auth`), sem nada do que foi digitado. Campos com `password`, `token`, `secret`, `hash`, `api_key` ou `certificate_file` saem como `***`. `GET /:id` deve devolver o mesmo DTO que `PUT`. Entradas de usuários `DEVELOP` só aparecem para `DEVELOP`. Histórico de um registro (CFG-070): `POST /audit-logs/filter` aceita `entity_id` (exige `entity_type`); o cadastro grava o `entity_id` com o `id` da resposta.
10. **Criação de nova entidade:** siga os 12 passos da skill `lumini_hub_entity_creation` (`models` → `dto` → `repository` → `validator` → `service` → `handlers` → `routes` → wiring no `main.go` → `AutoMigrate` → `seed` → `PermissionCatalog` → Swagger + testes). **Antes de modelar:** defina escopo multiempresa (Passo 0: restrita à empresa, global M:N `<entity>_companies` ou global sem escopo) e se é configuração 1:1 (Passo 0.5: **sem `Delete`** e sem permissão `.delete`). Arquivos sempre em `snake_case`.

---

## Banco, seed, migrações e testes

- **Conexões (por serviço, em `database.InitDB`):** `DB_MAX_OPEN_CONNS` (20), `DB_MAX_IDLE_CONNS` (5), `DB_CONN_MAX_LIFETIME_MIN` (30), `DB_CONN_MAX_IDLE_MIN` (5); inteiros > 0, paradas ≤ abertas. Dentro de `uow.Execute`/`db.Transaction` use só o `uow`/`tx` recebido: pedir outra conexão ali pode travar o serviço.
- **`DB_AUTO_MIGRATE`** (`common/config`, padrão `true`; valor inválido falha no `Load()`):
  - `true`: cada serviço roda `AutoMigrate` das próprias tabelas; `api.auth` executa `AutoMigrate` → `seed.SyncCatalog` → `seed.BootstrapAdmin` → `seeder.SeedMenuItems` → migrações SQL → `dbversion.Record`.
  - `false`: nenhum serviço migra/semeia; todos chamam `dbversion.Check` e **recusam subir** se o banco estiver atrás de `dbversion.Required` ou houver migração SQL pendente.
- **Versão do banco (`Backend/common/dbversion/dbversion.go`):** `AppVersion` (`ano.versao_do_banco.sequencia_versao.sequencia_patch`) é editada em todo release; `Required` sobe `+1` apenas quando o release muda o banco. Leia sempre `dbversion.go`, `PROXIMA_VERSAO.md` e `releases/` para saber a versão atual (nunca fixe a versão nestas regras).
- **Migrações SQL versionadas:** o que o `AutoMigrate` não faz (remover índice/constraint, ajustar dados) vai em `Backend/common/dbversion/migrations/NNNN_descricao.sql` (`go:embed`), idempotente, sem `BEGIN`/`COMMIT`, tolerando tabela inexistente (`to_regclass(...)` em bloco `DO`). Nunca edite migração já aplicada: crie outra. Serviço com tabelas alteradas por migração SQL roda o `AutoMigrate` por `dbversion.AutoMigrate` (mesma trava das migrações, pois os serviços sobem juntos), como o `api.core`.
- **Catálogo de permissões:** `Backend/microservices/api.auth/seed/permission_catalog.go` é a fonte única. Toda permissão usada em `RequirePermission("...")` deve estar nele. O seed cria apenas o role `ADMIN` (nunca `DEVELOP`).
- **Sem seed de geografia:** países, estados e cidades são criados sob demanda na consulta de CEP (`GET /api/cep/:cep`); a cidade também pode ser cadastrada à mão (`POST /api/cities`, código IBGE opcional, busca em `POST /api/cities/filter`). Grave cidades só pelo `GeographyRepository`, que trava o estado (`LockState`) para não duplicar.
- **Testes Postgres:** usam `testutil.OpenTestDB` com `TEST_DATABASE_URL` apontando para banco cujo nome termine em `_test` (cada teste roda em schema descartável `t_<hex>`). Nunca aponte para o banco de dev.

---

## E-mail e parâmetros gerais

- **SMTP (`api.core`):** `system_settings` (linha única `id = 1`, padrão global) e `company_email_configs` (1:1 opcional). Resolução: empresa → cadeia de `ParentID` até Matriz → sistema. Senha criptografada (nunca sai na API, `has_password`). Templates em `common/mail/templates` (`go:embed`).
- **Envio entre serviços:** quem não é `api.core` chama `/api/internal/mail/...` (fora do gateway, `middlewares.ServiceAuthMiddleware` com token de serviço de 30s) via `common/internalmail` e `CORE_SERVICE_URL`.
- **Recuperação de senha & convites:** `password_reset_tokens` (só hash SHA-256, uso único, `purpose`: `reset` 30min ou `invite` 7d; link usa `system_settings.app_base_url`). Cadastro de usuário sempre envia e-mail (`user_invite` ou `user_welcome`), em segundo plano: a resposta não espera e a falha vira notificação. SMTP inteiro em até 20 s; rota que espera o envio usa `httpdeadline.Middleware` (25 s; 28 s no gateway via `IsMailTest`; geral 10 s). `must_change_password` redireciona para `/change-password`.
- **Quem nunca entrou (`CFG-088`, `last_login` vazio):** só aí o nome de usuário muda (depois, 400) e o usuário é excluído (depois, 409: desativar), conferido com a linha travada; a exclusão invalida os links abertos. `username` e `email`: únicos só entre os não excluídos (migração `0006`), "em uso" ignora maiúsculas. Não regrave o usuário com `Save` sem travar a linha. O `refresh-token` recusa sessão anterior à criação da conta ou à exclusão de um homônimo; o `prepareDatabase` remove `users_*_key` antes do `AutoMigrate`.
- **Notificações (`CFG-087`, tabela `notifications`):** **toda rotina nova avalia se alguém precisa ser avisado** do que não verá na tela (falha ou fim em segundo plano, prazo, pendência de outra pessoa); se sim, já sai com o aviso, na mesma tarefa; se não, registre em uma linha. Avise só por `NotificationService.Notify` (`api.auth`), com `level` `info|success|warning|error` e `link` vazio ou interno (uma única `/`); sem senha, token ou link de convite, e a falha do aviso só vai para o log, sem afetar a ação principal. Rotas `/api/notifications` (`GET`, `GET /unread-count`, `PUT /:id/read`, `PUT /read-all`): só sessão, só as do próprio usuário. E-mail de cadastro/reenvio que falha avisa quem pediu (`user_email_failed`).
- **Parâmetros gerais (`CFG-048`):** não existe tabela genérica chave/valor. Parâmetro global vai como **coluna tipada** em `system_settings`; parâmetro por empresa vai para coluna em `companies` ou tabela 1:1 por assunto. **Pergunte ao usuário antes de criar nova tabela 1:1.**

---

## Arquitetura e padrões obrigatórios do frontend

- **Stack:** Vite + React 18 + TypeScript + React Router v6 + Ant Design v5 (`antd` única lib de UI; sem Tailwind/rizzui/Radix). Alias `@/*` → `Frontend/src/*`. Porta fixa `3000`.
- **Camadas:** `src/types/` (espelhando DTOs Go), `src/services/` (tudo via `services/common/api.ts`, `withCredentials: true`, **nunca** chamar axios fora de `src/services/` e sempre passar pelo gateway `:4000`), `src/schemas/` (Zod alinhado ao `binding`), `src/contexts/` (`AuthContext`, `ThemeContext`), `src/routes/`, `src/pages/`, `src/components/`.
- **Menu lateral dinâmico:** vem de `user.menuItems` (tabela `menu_items` no `api.auth`, ícones `ph:` do Iconify, desenhados pelo `AppIcon` e sem busca na internet: **ícone novo precisa entrar em `components/common/icons-data.ts`**, senão aparece o neutro). Use `id` do item como `key` do `Menu` (nunca `href`, que pode repetir). **Confira os `href` reais do banco** antes de criar rotas novas. Favoritos: até `5` (`MaxMenuFavorites` / `MAX_MENU_FAVORITES`, manter iguais); na gaveta ficam num bloco próprio, acima do título "Menu principal". O logo do topo do menu leva a `/`.
- **Telas sob demanda:** tela nova entra no `router.tsx` por `lazyScreen(() => import("@/pages/..."), "NomeDaPagina")`, nunca por `import` no topo (só o `LoginPage` fica no pacote inicial).
- **CRUD em página inteira:** criar/editar são páginas dedicadas (`Create*Page`, `Edit*Page` em `router.tsx`), **nunca modais**. Modais servem apenas para confirmação destrutiva/ação. Única exceção: **cadastro rápido de apoio**, com poucos campos, aberto de dentro de outro formulário (como a cidade, `CityCreateModal`). Formulários usam `react-hook-form` + `zodResolver` + `FormField`; formulários longos usam `antd Tabs`.
- **Enter e Ctrl + Enter:** todo formulário de cadastro ou configuração (inclusive em modal) usa `KeyboardForm` (`components/common/`) no lugar do `<form>`, com o Salvar em `htmlType="submit"` e um `onSubmit` que devolve a promessa. Ele cuida do Enter (próximo campo), do Ctrl + Enter (salvar), da gravação dupla e da dica na barra de status. Login, senha, buscas e filtros não usam.
- **Avisos:** só pelo `useFeedback`: `success`, `error` (falhou), `warning` (foi feito, mas algo pede atenção) e `info`.
- **Layout, listas e responsividade:**
  - Toda página começa com `PageHeader`; cadastre telas novas em `src/utils/breadcrumb.ts`.
  - Breakpoints: `>=992px` menu fixo, `768–991px` só ícones + gaveta, `<768px` só gaveta.
  - **Posição do rótulo:** formulário de 1 coluna pode ter rótulo ao lado; formulário com **2 ou mais colunas por linha** usa rótulo **em cima** com `stacked` em **todos** os campos (nunca misturar na mesma tela).
  - Toda lista de cadastro usa `ResponsiveTable` (tabela `>=768px` / cartões `<768px`, ações via `RowAction[]`, `scroll={{ x: "max-content" }}`, `useActionButtonSize()`, `aria-label` em botão só com ícone). Com `loading` e a lista vazia, ele mostra um skeleton sozinho (a tela começa com `loading` em `true`; `twoLineRows` se a linha tiver duas linhas de texto).
  - **Coluna `id` é a 1ª coluna** da grid em toda tabela/listagem de entidade salva (não aparece no cartão mobile).
  - Listas paginadas buscam no servidor (`POST .../filter` + `useDebouncedValue`) com filtros na gaveta `FilterDrawer` + `FilterButton`; `Select` com `allowClear` e placeholder `"Todos…"` (sem opção `"Todos"` real).
- **Máscaras:** CPF/CNPJ/telefone/CEP usam máscara na tela, mas enviam e gravam **somente dígitos puros** na API/banco. Exceção: o CNPJ é gravado sem pontuação e com letras maiúsculas quando houver (formato alfanumérico, em clientes, fornecedores e empresas). Backend: `utils.NormalizeDocument`, `utils.IsValidCPF`, `utils.IsValidCNPJ`. Frontend: `MaskedInput` (`components/common/`) com `utils/masks.ts`, e `utils/document.ts` para validar CPF/CNPJ.
- **Formato dos nomes:** nome de pessoa e cidade é ajustado pelo backend ao salvar ("Maria da Silva"): `utils.FormatName` e, no sobrenome separado, `utils.FormatSurname`. Razão social e nome fantasia ficam como digitados (`utils.CollapseSpaces`). Comparação sem acento: `utils.FoldText`.
- **Clientes e fornecedores:** as regras comuns ficam em um lugar só, no `api.core` (`domain/person.go`, `validator/person_*.go`, `service/person_lists.go`, `repository/person_query.go`). Mude ali, não em cópias. Só o cliente tem celular único. No frontend, as telas (`/customers` e `/suppliers`) também são as mesmas, em `components/person/`, e o que muda fica em `person-registry.ts`.
- **Contatos, endereços e CEP:** reaproveite `ContactsFields` e `AddressesFields` (`components/address-contact/`, dentro de um `FormProvider`) e `schemas/address-contact-schema.ts`, como na tela de Clientes (`/customers`). No `useFieldArray`, `keyName` diferente de `id`, para não perder o `id` do banco. O CEP é só um auxílio: consulta que falha é aviso (`warning` do `FormField`) e não impede salvar; consulta que funciona pergunta antes de sobrescrever o que já está preenchido; a cidade é escolhida ou cadastrada no `CitySelect`.
- **Nome de pessoa física:** um campo só na tela, "Nome completo", separado e juntado por `splitFullName` / `joinFullName` (`utils/person-name.ts`).
- **Erro da API no frontend:** `getApiErrorMessage(error, "texto da tela")` (`utils/api-error.ts`), que com o sistema fora do ar devolve "Sistema indisponível no momento..."; para distinguir, `isUnavailableError`.
- **Tempo limite (`api.ts`):** geral 30 s; chamada demorada informa o `timeout` no serviço (e-mail de teste 40 s, arquivo 120 s); a mensagem de demora vem do `getApiErrorMessage` e, na gravação, diz que a ação pode ter sido concluída; só a renovação recusada (401/403) leva ao login.
- **Siglas brasileiras:** `CNPJ`, `CPF`, `CEP`, `RG` mantêm o nome brasileiro em todas as camadas (Go, JSON, SQL, TS, Zod). Substantivos comuns seguem em inglês (`Company`, `User`, etc.).

---

## Fluxo de trabalho, papéis e planejamento

- **Usuário conduz tudo:** cada tarefa nasce numa conversa; **sem Kanban** e **sem subagentes automáticos** (só crie subagentes se o usuário pedir).
- **Escopo estrito:** faça apenas o pedido. Ao ver bug, melhoria ou dívida fora do escopo, avise em 1 linha e pergunte antes de agir.
- **Serviços e navegador:** **nunca** derrube ou reinicie o backend do usuário (`run_services.bat` / `go run`); peça a ele. Automação de navegador (`agent-browser` ou browser tool) **só quando o usuário pedir** ou for a única forma.
- **Controle em `Documentos/Planejamento/`:**
  - `BACKLOG.md`: IDs `PREFIXO-NNN` (sequencial por módulo, nunca reaproveitado). `[x]` só depois que o usuário testar e aprovar (ele marca, ou o PO quando ele avisar); ao implementar, mantenha `[ ]` com `(implementado, aguardando teste)`.
  - `PROXIMA_VERSAO.md`: registro incremental desde o último release (acrescente uma linha ao terminar cada tarefa e mostre ao usuário).
  - `TASK_BACKEND.md` e `TASK_FRONTEND.md`: escopo fechado da tarefa em execução, um arquivo por área, usado na passagem PO → Executor → Revisor. Cada conversa de Executor ou Revisor cuida de uma área só e não altera a outra. Os resumos do Executor, do Revisor e do PO ficam na seção `## Andamento` do próprio arquivo.
  - `SPRINT_ATUAL.md`: itens da sprint ativa, que define o corte da próxima versão (uma sprint = uma versão).
  - Não edite `tasks_*.md` (arquivados ou `tasks_integrations.md`) nem escreva `Historico/log_*.md` sem pedido explícito. Nunca leia arquivos inteiros de `Arquivo/` (pesquise o trecho).
- **Releases:** quando solicitado, leia `PROXIMA_VERSAO.md`, atualize `dbversion.go` (`AppVersion` sempre, `Required` se mudou banco), gere `releases/Release_<versão>.md` no formato de `releases/Release_2026.6.7.0.md` (portal, para quem usa o sistema: só `1. Novidades` e `2. Correções`, simples, sem nada técnico e só com o que foi realmente testado), gere `deploy/Deploy_<versão>.md` com as informações internas (banco, servidor, conferências; **nunca** IP, servidor, usuários/dados de teste ou valores de senhas/segredos em nenhum dos dois) e zere `PROXIMA_VERSAO.md`.
- **Branches:** `develop` = homologação (VM de testes); `master` = produção (**nunca** faça merge na `master` por conta própria; hotfix sai da `master` e volta para a `develop`).
- **4 papéis de trabalho (`.agent/roles/`):** `po_scrum.md` (PO/Scrum Master), `executor.md` (Executor estrito), `revisor.md` (Revisor/QA, não altera código) e `release.md` (Release Manager & DevOps). Todos seguem também o `ciclo.md` (ciclo da tarefa e da sprint). No Claude Code, os mesmos papéis são os comandos `/po`, `/executor`, `/revisor` e `/release`, que só apontam para esses arquivos.
- **Skills:** `.agents/skills/` (espelhando `.claude/skills/`): `lumini_hub_dev_flow`, `lumini_hub_backend_architecture`, `lumini_hub_entity_creation`, `agent-browser`.
- **Referência estendida:** `CLAUDE.md` (na raiz do repositório) e `.claude/rules/` (um arquivo por área: `backend`, `rbac-sessao`, `banco`, `email`, `auditoria`, `menu`, `frontend`, `integracoes`).
