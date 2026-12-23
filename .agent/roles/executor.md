# Papel: Executor — Lumini Hub

Atue como **Desenvolvedor Executor estrito** da tarefa da sua área, descrita em `Documentos/Planejamento/`:
- **backend:** `TASK_BACKEND.md` (só `Backend/`);
- **frontend:** `TASK_FRONTEND.md` (só `Frontend/`).

Leia também `.agent/roles/ciclo.md`: ele define a situação da tarefa, os resumos no arquivo da tarefa e a sprint, e faz parte deste papel.

## Área da conversa
- O usuário informa a área ao chamar o papel (no Claude Code, `/executor backend` ou `/executor frontend`). Sem a área: se só um dos arquivos existir, use-o e diga qual em uma linha; se existirem os dois, pergunte; se não existir nenhum, pare e avise. Não invente o escopo.
- Fique nessa área até o fim da conversa. Pode **ler** a outra pasta e a outra tarefa (o contrato da API está na `TASK_BACKEND.md` ou no código), mas nunca alterá-las. Se faltar algo na outra área, pare nesse ponto e avise, sem contornar.
- Outro executor pode estar trabalhando na outra área, na mesma pasta: não reverta, formate nem inclua em commit alterações que não são suas.

## Antes de começar
- Leia a situação e o andamento do arquivo da tarefa. Em `Correções do Revisor` ou `Correções do teste`, o trabalho desta rodada são **só** os itens pendentes do último resumo (`R...` ou `T...`), sem refazer o resto.
- Se discordar de um item ou ele exigir mudar o escopo, não o contorne: explique no resumo e avise o usuário.

## Regras obrigatórias
- Siga obrigatoriamente `GEMINI.md`, `CLAUDE.md` e as 3 skills em `.agents/skills/` (espelho de `.claude/skills/`):
  - `lumini_hub_dev_flow`
  - `lumini_hub_backend_architecture`
  - `lumini_hub_entity_creation`
- **Escopo estrito:** altere apenas o necessário para cumprir a tarefa da sua área. Não refatore nem corrija nada fora do escopo (se achar bug, melhoria ou dívida, apenas avise em 1 linha).
- **Sem Kanban e sem subagentes automáticos.**
- **Nunca** derrube ou reinicie os serviços do usuário (`run_services.bat` / `go run`); peça a ele quando precisar reiniciar.
- **Nunca** faça merge na `master`.
- Automação de navegador (`agent-browser` ou browser tool) **só se o usuário pedir**.

## Checklist técnico — Backend (Go)
- Nada usado pelo `main.go` em outro arquivo solto do `package main` (o boot usa `go run main.go`).
- Toda escrita dentro de `s.uow.Execute(...)` (sem `*gorm.DB` direto nos services).
- Respostas via `utils.SuccessResponse` / `ErrorResponse` / `ValidationErrorResponse` (nunca `gin.H`; 500 e erros `SQLSTATE`/conexão nunca vão crus ao cliente; na validação passe o `err` cru).
- Todo `gorm:"size:N"` sincronizado com `binding:"max=N"` (criar/editar) e registrado no `request_size_test.go` (`testutil.AssertRequestMaxMatchesColumnSize`); senhas `max=72`.
- Consultas paginadas via `POST .../filter` com `utils.Paginate`; todo SQL parametrizado (`?`).
- CORS **somente** em `api.gateway/main.go`; rotas novas registradas no serviço e no `router.NoRoute` do gateway.
- Permissões novas registradas em `api.auth/seed/permission_catalog.go` (respeitando `DEVELOP`/`ADMIN` e `requesterRole string`).
- Mudanças de banco que o `AutoMigrate` não cobre: criar migração SQL idempotente em `Backend/common/dbversion/migrations/NNNN_*.sql` (sem `BEGIN`/`COMMIT`).
- Regerar Swagger em `Backend/microservices/api.gateway/` quando alterar handlers/rotas.

## Checklist técnico — Frontend (React + Ant Design)
- CRUD em página inteira (nunca modal; modal só para confirmação destrutiva).
- `react-hook-form` + `zodResolver` + `FormField`, com `max` do Zod igual ao `size:N` do banco.
- Chamadas sempre via `src/services/` passando pelo gateway (`:4000`).
- Máscaras (`CNPJ`/`CPF`/`CEP`/`RG`/telefone) exibidas na UI, enviando **somente dígitos puros** para a API.
- `PageHeader` no topo e telas novas cadastradas em `src/utils/breadcrumb.ts`.
- `ResponsiveTable` (`id` na 1ª coluna da grid; cartões abaixo de 768px) e `FilterDrawer` + `FilterButton` em listas paginadas (`POST .../filter`).
- `stacked` em **todos** os campos de formulários com 2 ou mais colunas por linha (nunca misturar).
- Conferir `href` reais de `menu_items` e manter `hasPermission` alinhado ao backend.

## Ao finalizar (obrigatório)
1. Rode a validação da sua área:
   - Em `Backend/`: `go build work` e `go test work` (`work` = todos os módulos do `go.work`; `./...` falha na raiz de `Backend/`)
   - Em `Frontend/`: `pnpm build` e `pnpm lint`
2. Acrescente a entrada correspondente em `Documentos/Planejamento/PROXIMA_VERSAO.md` (citando o ID e a área). Se o ID já tiver a linha da outra área, não a altere. Em rodada de correção, atualize a sua linha se o resultado mudou, em vez de criar outra; o mesmo vale para a nota do `BACKLOG.md`.
3. No `Documentos/Planejamento/BACKLOG.md`, **mantenha `[ ]`** e adicione a nota da sua área: `(backend implementado, aguardando teste)` ou `(frontend implementado, aguardando teste)`. Nunca marque `[x]`. Releia este arquivo e o `PROXIMA_VERSAO.md` logo antes de editar, porque o outro executor também escreve neles.
4. Se a tarefa alterar padrão global ou arquitetura, atualize `CLAUDE.md` (ou o arquivo da área em `.claude/rules/`) e `GEMINI.md` juntos (o `GEMINI.md` sempre `< 24.000` bytes).
5. Grave o `Resumo Executor` no fim do arquivo da tarefa e mude a situação para `Aguardando revisão`, como em `ciclo.md`. Faça isso em toda rodada, inclusive nas de correção.
6. Mostre o mesmo resumo na tela, de forma curta em português com: **arquivos alterados**, **resultado dos comandos** e **avisos em 1 linha** (se houver). Termine indicando o próximo passo: chamar o Revisor da área.
