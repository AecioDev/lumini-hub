# Tarefa de backend: corrigir ou excluir um usuário que nunca entrou

- **Sprint:** 2
- **Situação:** Concluída (rodada 3)
- **ID:** CFG-088
- **Escrita em:** 28/12/2026
- **Área:** `Backend/`, mais `.claude/rules/` e `GEMINI.md`
- **Depende de:** CFG-077, em commit no `c036946`. A tela é a `TASK_FRONTEND.md`, feita ao mesmo tempo com o contrato abaixo. **Tem mudança de banco:** índices de `users`, por migração SQL.

## Objetivo

Enquanto o usuário não fizer o primeiro login (`last_login` vazio), o nome de usuário pode ser corrigido e o cadastro pode ser excluído. Depois, nenhum dos dois: o caminho é desativar.

## Situação atual

- `PUT /users/:id` ignora o nome de usuário.
- `DELETE /users/:id` exclui (soft delete) qualquer usuário, mesmo quem já entrou.
- `users.username` e `users.email` têm `UNIQUE` comum, que conta os excluídos: o validador deixa recadastrar e o banco recusa. O CFG-050 resolveu isso em outras tabelas, não em `users`.
- O login ignora maiúsculas, mas o cadastro não: `Maria` e `maria` podem coexistir.
- Dois reenvios de convite ao mesmo tempo deixam dois links válidos (`createToken`).

## Contrato (vale para as duas tarefas)

| Rota | Mudança |
|---|---|
| `PUT /users/:id` | Aceita `username` (opcional, mesmas regras do cadastro). Ausente ou igual ao atual: nada muda. Diferente e o usuário já entrou: 400 no campo `username`, "o nome de usuário não pode mudar depois do primeiro acesso". Em uso: 400 no campo `username`, como no cadastro |
| `DELETE /users/:id` | Só para quem nunca entrou. Se já entrou: 409, "Este usuário já entrou no sistema e não pode ser excluído. Desative o cadastro." |
| `GET /users/:id` | Passa a devolver `pending_invite` (`true` = nunca entrou), como a lista já faz |

Permissões atuais: `users.edit` e `users.delete`.

## Decisões fechadas

1. "Nunca entrou" é conferido **no momento da gravação**, no próprio banco (`last_login IS NULL` na condição ou com a linha travada). Se a pessoa entrar no meio, a mudança é recusada.
2. A exclusão continua soft delete e, na mesma transação, invalida os links abertos do usuário. O link de um excluído não funciona mais, nem para definir a senha.
3. **Banco:** `username` e `email` com índice único só entre os não excluídos, no padrão do CFG-050: tag no modelo e migração `0006_...sql`, que remove a restrição antiga em banco existente. Idempotente e segura em banco novo. Não alterar `dbversion.go`.
4. A conferência de nome de usuário e de e-mail em uso passa a ignorar maiúsculas, no cadastro e na edição. Registros já existentes não mudam, e editar outro campo de quem já está em conflito continua possível.
5. Trocar o nome de usuário não invalida o convite: o link aberto continua valendo.
6. `createToken` trava a linha do usuário na transação: com reenvios simultâneos, só o último link vale. O mesmo travamento protege a exclusão contra um reenvio no mesmo instante.
7. A regra do DEVELOP continua: quem não é DEVELOP recebe 404 para usuário DEVELOP. Ninguém exclui a si mesmo.
8. As duas ações continuam na Auditoria, com o antes e o depois.

## Fica de fora

Exclusão definitiva dos dados, restaurar excluído, trocar o nome de usuário de quem já entrou e juntar cadastros que hoje só diferem em maiúsculas.

## Critérios de aceite

1. Contrato atendido, para quem nunca entrou e para quem já entrou.
2. Excluído: o login é recusado, o link não funciona, some da lista, e o mesmo nome de usuário e e-mail podem ser cadastrados de novo, inclusive duas vezes seguidas.
3. Login no mesmo instante da exclusão ou da troca: nunca fica um usuário com acesso e excluído pela regra nova.
4. A migração funciona em banco novo e em banco existente (v6), com usuários já excluídos, e subir de novo não repete nada.
5. Dois não excluídos com o mesmo nome de usuário ou e-mail continuam impossíveis, também em cadastros simultâneos.
6. Swagger regerado; `banco.md`, `email.md` e `GEMINI.md` em dia (este abaixo de 24.000 bytes); mudança de banco no `PROXIMA_VERSAO.md`.

## Divisão dos testes (para não repetir)

- **Executor:** `go build work`, `go vet work`, `go test work` sem banco e testes automáticos das decisões (os de banco seguem o padrão do projeto).
- **Revisor:** critérios 1 a 5, com Postgres descartável.
- **Usuário:** o roteiro na tela.

## Andamento

### Resumo Executor: rodada 1 (28/12/2026)
- **Feito:** contrato e decisões 1 a 8. Exclusão e edição com a linha travada; login recusado se a conta foi excluída ou renomeada antes de gravar o `last_login`; `createToken` e `ResetPassword` travam o usuário; índices parciais e migração `0006`.
- **Além do texto da tarefa (conferir):** `ChangePassword` grava só as colunas da senha (o `Save` podia apagar o `last_login` ou reativar um excluído); cadastro e edição entram em fila (advisory lock) para "maria" e "Maria" simultâneos; `refresh-token` recusa sessão emitida antes de a conta existir (agora o nome de um excluído pode ser reusado, e excluídos antigos que já tinham entrado poderiam ter sessão aberta).
- **Arquivos alterados:** `api.auth` (`domain/user.go`, `repository/user_repository.go`, `validator/user_validator.go`, `service/user_service.go`, `auth_service.go`, `password_reset_service.go`, `handlers/users.go`), `common/dbversion/migrations/0006_cfg088_usuarios_indices_parciais.sql`, Swagger, `rbac-sessao.md`, `banco.md`, `email.md`, `GEMINI.md`.
- **Validação:** `go build work`, `go vet work` e `go test work` (sem `TEST_DATABASE_URL`) passam; Swagger regerado.
- **Não verificado:** nada contra Postgres. Dependem dele: `service/user_never_logged_test.go`, `domain/user_index_test.go`, `TestMigracoesEmbutidas_UsuariosDeBancoAntigo` e os testes antigos de convite e recuperação. Só `domain/user_pending_invite_test.go` rodou.
- **Aviso:** a migração cobre o `UNIQUE` antigo com os nomes `uni_users_*` e `users_*_key`, mas com `DB_AUTO_MIGRATE` ligado o `AutoMigrate` roda antes dela e só sabe remover `uni_users_*`: num banco com `users_*_key` o boot pararia. Conferir o nome no banco v6.

### Resumo Revisor: rodada 1 (28/12/2026): CORREÇÕES
- **Conferido (Postgres descartável):** `common` e `api.auth` com banco (só falham o teste do R1.1 e o `TestMainCompilaSozinho`, por não haver `go` no container); critérios 1 a 5 pelos serviços reais atrás do gateway, inclusive DEVELOP (404) e Auditoria; banco novo e banco v6 (commit `ee8dfc5`, restrições `uni_users_username` e `uni_users_email`), com excluídos, subindo duas vezes; concorrência repetida, sem deadlock e sem 500. Os quatro acréscimos são necessários e não quebraram a renovação de sessão (antiga e de conta recém-criada), a troca da própria senha nem o convite.
- **R1.1** (média) `service/user_never_logged_test.go:94-96`: `TestEmUso_IgnoraMaiusculas` falha com banco. `ValidationErrors.Error()` devolve só a primeira mensagem, então a do e-mail nunca aparece → conferir pelos campos (`FieldMessages()`). Com essa asserção corrigida (cópia fora do repositório), o pacote `service` passa inteiro.
- **R1.2** (baixa) `domain/user.go` + `api.auth/main.go` (`prepareDatabase`): com restrições chamadas `users_username_key`/`users_email_key` e `DB_AUTO_MIGRATE=true`, o `api.auth` não sobe (`constraint "uni_users_username" of relation "users" does not exist`), porque o `AutoMigrate` roda antes da `0006`. Com `false`, o boot manda ligar a opção, que então falha. O banco v6 usa `uni_*`, logo não há caso real conhecido → remover as restrições `users_*_key` antes do `AutoMigrate`, com teste desses nomes.
- **R1.3** (baixa) `service/auth_service.go` (`RefreshToken`): a conta recriada recusa a sessão antiga (401), mas renomear um usuário que nunca entrou, criado antes daquela sessão, para o nome de um excluído antigo faz a sessão do excluído renovar nessa conta (200) → recusar também quando houver excluído com o mesmo nome e `deleted_at` posterior à emissão do token (`Unscoped`), com teste. Só alcança excluídos antes desta versão, enquanto o token de renovação vale.
- **Avisos (sem correção nesta tarefa):** com `DB_AUTO_MIGRATE=false` o serviço só sobe depois de a `0006` ser aplicada (comportamento já existente; levar ao `Deploy`). A troca da senha de outro usuário exige `current_password` (igual no v6), então "troca pelo admin junto com exclusão" não foi exercida. Na Auditoria, o `PUT` mostra também perfil, permissões e `last_login` como alterados sem terem mudado; o formato da resposta não mudou nesta tarefa (não conferido no v6).

### Resumo Executor: rodada 2 (28/12/2026)
- **R1.1:** corrigido: o teste confere `FieldMessages()` e exige os erros de nome e de e-mail.
- **R1.2:** corrigido: o `prepareDatabase` remove `users_username_key` e `users_email_key` antes do `AutoMigrate` (só com a opção ligada). Teste em `bootstrap_test.go`.
- **R1.3:** corrigido: o `RefreshToken` recusa quando há excluído com o mesmo nome e `deleted_at` igual ou posterior à emissão; a checagem do `created_at` continua. Os dois casos estão em `TestRefresh_NomeDeExcluido`. Como a emissão não tem fração de segundo, uma sessão aberta no mesmo segundo da exclusão de um homônimo é recusada na renovação.
- **Arquivos alterados:** `api.auth/main.go`, `bootstrap_test.go`, `service/auth_service.go`, `service/user_never_logged_test.go`, `rbac-sessao.md`, `banco.md`, `GEMINI.md`.
- **Validação:** `go build work`, `go vet work` e `go test work` (sem `TEST_DATABASE_URL`) passam.
- **Não verificado:** os testes com banco (os três acima).

### Resumo PO: rodada 2 (28/12/2026): LIBERADA PARA TESTE
- R1.1 a R1.3 conferidos pelo PO, no lugar do Revisor: leitura das correções e `go test` de `api.auth` e `common` com Postgres descartável, tudo passando, inclusive os três testes das correções.
- Aceito: quem fizer login no mesmo segundo da exclusão de um homônimo precisa entrar de novo depois.
- **Para o Deploy:** com `DB_AUTO_MIGRATE=false`, o serviço só sobe depois de a migração `0006` ser aplicada.

### Correções do teste: rodada 2 (28/12/2026)
- Roteiro aprovado pelo usuário, com um ajuste:
- **T2.1** O nome do usuário é gravado como foi digitado ("arthur da silva pires"). Esperado: `utils.FormatName` antes da validação, no cadastro e na edição, como em clientes e fornecedores ("Arthur da Silva Pires"). Vale só para o nome, não para o nome de usuário. Registros antigos não mudam sozinhos: são ajustados ao serem salvos.

### Resumo Executor: rodada 3 (28/12/2026)
- **T2.1:** corrigido: `utils.FormatName` no nome, antes da validação, no cadastro e na edição (únicos caminhos do `api.auth` que recebem nome de pessoa); nome só com espaços é recusado no cadastro. Regra em `backend.md`.
- **Validação:** `go build work`, `go vet work` e `go test work` sem banco passam, com `domain/user_name_test.go`; testes com banco não rodados.

### Resumo PO: rodada 3 (28/12/2026): LIBERADA PARA TESTE
- T2.1 lido pelo PO; `go test` de `api.auth` e `common` com Postgres descartável, tudo passando.

### Resumo PO: rodada 3 (28/12/2026): CONCLUÍDA
- Testada e aprovada pelo usuário em 28/12/2026.
