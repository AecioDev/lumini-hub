# Tarefa de backend: quem cadastrou e quem alterou

- **Sprint:** 2
- **Situação:** Concluída (rodada 2)
- **ID:** CFG-070
- **Escrita em:** 29/12/2026
- **Área:** `Backend/`, mais `.claude/rules/` e `GEMINI.md`
- **Depende de:** nada. A tela é a `TASK_FRONTEND.md`, feita ao mesmo tempo com o contrato abaixo. Sem mudança de banco.

## Objetivo

Dar à tela o que falta para mostrar "Cadastrado por" e "Última alteração por" em Clientes, Fornecedores e Empresas, e o histórico de um registro na Auditoria.

## Situação atual

- `GET /customers/:id`, `/suppliers/:id` e `/companies/:id` devolvem `created_by` e `updated_by` só com o `id` preenchido, mais `created_at` e `updated_at`.
- Os nomes ficam no `api.auth`, e os serviços não fazem join entre si.
- O filtro da Auditoria não aceita o número do registro. No cadastro (`POST`), o log fica com `entity_id` vazio, porque a rota não tem `:id`.
- Trocar ou remover o logo da empresa não grava `updated_by`.

## Contrato (vale para as duas tarefas)

**`GET /api/users/names?ids=3,5`** (novo, no `api.auth`): exige só estar logado, sem `users.view`. Devolve em `data` a lista `[{ "id": 3, "name": "Maria da Silva", "deleted": false }]`.
- De 1 a 100 IDs, inteiros positivos; repetidos contam uma vez. Fora disso, 400.
- Usuário excluído também vem, com `deleted: true`. ID inexistente fica fora da lista, sem erro.
- Usuário do perfil DEVELOP, para quem não é DEVELOP: `name` é "Suporte do sistema" e `deleted` é `false`.
- Nunca devolve nome de usuário, e-mail, perfil nem outro dado.

**`POST /api/audit-logs/filter`**: aceita `entity_id` (opcional, texto só com dígitos, até 20), que exige `entity_type`; sem ele, 400. Traz as alterações, a exclusão e o **cadastro** daquele registro.

Os três `GET /:id` continuam com o formato de hoje: a tela usa o `id` de `created_by` e `updated_by`.

## Decisões fechadas

1. O `LoggerMiddleware` passa a gravar o `entity_id` também no cadastro, com o `id` da `data` da resposta. Vale mesmo quando o conteúdo é grande e só a lista de campos é guardada.
2. Para os cadastros já gravados sem `entity_id`, o filtro também procura o `id` em `details.after`. SQL só com parâmetros.
3. A comparação do registro é exata: 1 não traz 12.
4. A regra que esconde de quem não é DEVELOP o que o DEVELOP fez continua valendo no filtro novo.
5. Trocar ou remover o logo da empresa grava `updated_by`. Contatos e endereços são salvos com o cliente ou fornecedor, então já contam.
6. `updated_by` continua ausente enquanto o registro nunca foi alterado.

## Fica de fora

Outros cadastros (usuários, perfis, cidades), configurações fiscais e de e-mail da empresa, chamada entre serviços para buscar nomes, e mudar a auditoria de contas de acesso.

## Critérios de aceite

1. Contrato atendido, inclusive os 400, usuário excluído, inexistente e DEVELOP.
2. O histórico de um cliente, um fornecedor e uma empresa traz cadastro, alterações e exclusão, para registros novos e antigos, e nada de outro registro ou de outro tipo.
3. Sem `audit.view`, o histórico continua dando 403. Sem login, a rota de nomes dá 401.
4. Trocar o logo registra quem trocou.
5. Swagger regerado; `auditoria.md`, a regra da área da rota nova e o `GEMINI.md` em dia (este abaixo de 24.000 bytes).

## Divisão dos testes (para não repetir)

- **Executor:** `go build work`, `go vet work`, `go test work` sem banco e testes automáticos das decisões (os de banco seguem o padrão do projeto).
- **Revisor:** critérios 1 a 4, com Postgres descartável.
- **Usuário:** o roteiro na tela.

## Andamento

### Resumo Executor: rodada 1 (29/12/2026)
- **Feito:** contrato inteiro. `GET /users/names`; `entity_id` no `POST /audit-logs/filter` (inclui cadastros antigos, só pela ação `POST /api/<tipo>` sem `entity_id`); `entity_id` gravado no cadastro (rota sem `:`); logo grava `updated_by`. `required_with` passou a responder "campo obrigatório" (`common/utils/response_validation.go`).
- **Arquivos alterados:** `common/middlewares/logger.go`, `common/utils/response_validation.go`; `api.auth`: `domain/audit_log.go`, `domain/user_names.go` (novo), `handlers/users.go`, `routes/routes.go`, `service/{audit_log,user}_service.go`, `repository/{audit_log,user}_repository.go`; `api.core`: `handlers/companies.go`, `service/company_service.go`; Swagger; testes; `.claude/rules/{auditoria,rbac-sessao}.md`, `GEMINI.md`.
- **Validação:** `go build work`, `go vet work` e `go test work` (sem `TEST_DATABASE_URL`) passaram; Swagger regerado.
- **Não verificado / avisos:** nada rodou contra Postgres. Dependem dele: `repository/record_history_repository_test.go` (`TestAuditLogHistoricoDeUmRegistro`, `TestUserFindNamesByIDs`) e os de logo em `company_service_test.go` (inclusive `TestEmpresa_LogoRegistraQuemAlterou`). Sem teste automático do 403 sem `audit.view` (rota não mudou). Cadastro antigo cujo conteúdo passou de 32 KB (só lista de campos) não tem o número e não aparece no histórico; resposta acima de 256 KB continua sem conteúdo e sem `entity_id`.

### Resumo Revisor: rodada 1 (29/12/2026): CORREÇÕES
- **Conferido:** diff e arquivos novos; testes com Postgres 16 descartável (`common` passou; `api.auth` 1 falha, R1.1; `api.core` 2 falhas fora desta tarefa); critérios 1 a 4 com os serviços atrás do gateway: atendidos. Logo, mensagem de validação e `entity_id` em `POST` que não é cadastro: sem problema que peça correção.
- **R1.1** (média) `api.auth/internal/repository/record_history_repository_test.go:22`: `TestAuditLogHistoricoDeUmRegistro` falha com banco (`relation "users" does not exist`), porque o filtro que esconde o DEVELOP lê `users` e `roles` e o teste só migra `SystemLog` → migrar também `Permission`, `Role` e `User`. Com essa mudança, aplicada só em cópia temporária, o teste passa.
- **Para o PO (fora desta tarefa):** `TestCliente_RegrasDepoisDasMigracoes` e `TestFornecedor_RegrasDepoisDasMigracoes` falham na migração `0006_cfg088` (`column "deleted_at" does not exist`); ela e esses testes não mudaram nesta tarefa (a 0006 é do commit `5aff1c3`).
- **Observações (sem ação):** `POST /cities` de cidade já existente gera registro de cadastro com o número dela (o registro já existia antes; só ganhou o `entity_id`). Filtro por registro com 200 mil linhas (40 mil do mesmo tipo): 130 a 280 ms pela API; usa o índice de `entity_type` e filtra o resto. Se o volume crescer muito, um índice `(entity_type, entity_id)` ajuda (mudança de banco, fora desta tarefa).

### Correções do PO: rodada 1 (29/12/2026)
- **P1.1** `api.core/internal/service/testhelpers_test.go:36`: a tabela `users` reduzida dos testes não tem `username`, `email` e `deleted_at`, e a migração `0006` (CFG-088) falha em `TestCliente_RegrasDepoisDasMigracoes` e `TestFornecedor_RegrasDepoisDasMigracoes`. Esperado: incluir as três colunas, sem mudar a migração. Só afeta os testes: o banco real sempre tem essas colunas.

### Resumo Executor: rodada 2 (29/12/2026)
- **R1.1** e **P1.1:** corrigidos só nos testes (migra `Permission`/`Role`/`User`; `users` reduzida ganhou `username`, `email` e `deleted_at`). `go vet` e `go test` dos dois pacotes passaram sem banco.

### Resumo PO: rodada 2 (29/12/2026): LIBERADA PARA TESTE
- R1.1 e P1.1 conferidos pelo PO: `go test` de `common`, `api.auth` e `api.core` com Postgres descartável, tudo passando.
- Aceito: cadastro antigo com mais de 32 KB não aparece no histórico do registro.

### Resumo PO: rodada 2 (29/12/2026): CONCLUÍDA
- Testada e aprovada pelo usuário em 29/12/2026, no computador e no celular.
