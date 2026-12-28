# Tarefa de backend: notificações do sistema (sininho)

- **Sprint:** 2
- **Situação:** Concluída (rodada 2)
- **ID:** CFG-087
- **Escrita em:** 28/12/2026
- **Área:** `Backend/`, mais `.claude/rules/` e `GEMINI.md`
- **Depende de:** nada. A tela é a `TASK_FRONTEND.md`, feita ao mesmo tempo com o contrato abaixo. **Tem mudança de banco:** tabela nova `notifications`.
- **Tarefa anterior (CFG-072):** concluída; o usuário só confere o IP em uma linha na grid.

## Objetivo

Avisar um usuário específico, dentro do sistema, de algo que lhe interessa. Primeiro uso: quem cadastrou um usuário fica sabendo que o e-mail dele não saiu.

## Banco: tabela `notifications`, do `api.auth`

| Coluna | Tipo | Observação |
|---|---|---|
| `id` | chave | |
| `created_at` | data e hora | |
| `user_id` | número, obrigatório | destinatário; índice em (`user_id`, `read_at`) |
| `type` | texto 50, obrigatório | código do assunto, como `user_email_failed` |
| `level` | texto 10, obrigatório | `info`, `success`, `warning` ou `error` |
| `title` | texto 150, obrigatório | |
| `message` | texto 500 | |
| `link` | texto 255 | caminho interno, começando com uma única `/`; vazio se não houver |
| `read_at` | data e hora, opcional | vazio = não lida |

Criada pelo `AutoMigrate`. Não alterar `dbversion.go`: a versão sobe no release.

## Contrato (vale para as duas tarefas)

Todas exigem sessão, sem permissão específica, e só enxergam as notificações do próprio usuário (ID tirado da sessão, nunca do pedido).

| Rota | Resposta em `data` |
|---|---|
| `GET /api/notifications?page=1&limit=20` | `{ "data": [...], "pagination": {...} }`, da mais nova para a mais antiga |
| `GET /api/notifications/unread-count` | `{ "count": 3 }` |
| `PUT /api/notifications/:id/read` | `null`; marcar de novo não muda a data; de outro usuário ou inexistente, 404 |
| `PUT /api/notifications/read-all` | `null` |

Item: `id`, `created_at`, `type`, `level`, `title`, `message`, `link`, `read_at` (`null` se não lida).

## Decisões fechadas

1. Um serviço único no `api.auth` cria notificações (`Notify` ou nome equivalente), com os cortes de tamanho e a validação de `level` e `link`. Quem quiser avisar alguém usa esse serviço, nunca a tabela direto.
2. **Primeiro uso:** em `POST /users` (convite ou boas-vindas) e em `POST /users/:id/invite`, se o e-mail falhar, quem fez o pedido recebe uma notificação: `type` `user_email_failed`, `level` `warning`, título "E-mail não enviado", mensagem com o nome do usuário cadastrado, o motivo e a orientação de usar "Reenviar convite", `link` `/settings/users`. A resposta das rotas não muda nesta tarefa (o envio em segundo plano é o CFG-077).
3. Falha ao criar a notificação vai para o log e nunca desfaz nem atrapalha a ação principal.
4. A mensagem nunca traz senha, token nem link de convite.
5. `/api/notifications` fica fora da auditoria: ler um aviso não é alteração de cadastro.
6. Rota nova no `api.gateway`, só com o prefixo, como as demais.

## Fica de fora

Avisos criados por outros serviços, para perfis ou para todos; tempo real (WebSocket); e-mail ou celular; excluir e limpar notificações antigas; preferências por usuário.

## Critérios de aceite

1. Contrato atendido, inclusive paginação com o teto de 100 e contagem certa depois de ler uma e ler todas.
2. Um usuário nunca vê, conta nem marca notificação de outro, nem sendo ADMIN ou DEVELOP. Sem sessão, 401.
3. E-mail com falha gera uma notificação para quem cadastrou, e só para ele; e-mail enviado não gera nenhuma.
4. O usuário é criado mesmo se a notificação falhar.
5. Sobe em banco novo e em banco já existente (v6), sem passo manual.
6. Nenhum segredo na notificação nem no log.
7. Swagger regerado; regra curta em `.claude/rules/` (arquivo novo `notificacoes.md`, citado na tabela do `CLAUDE.md`), `banco.md` e `auditoria.md` em dia, e `GEMINI.md` abaixo de 24.000 bytes.

## Divisão dos testes (para não repetir)

- **Executor:** `go build work`, `go vet work`, `go test work` sem banco e testes automáticos (os de banco seguem o padrão do projeto).
- **Revisor:** critérios 1 a 6 com Postgres descartável.
- **Usuário:** o roteiro na tela.

## Andamento

### Resumo Executor: rodada 1 (28/12/2026)
- **Feito:** tabela `notifications` no `AutoMigrate`; `NotificationService.Notify` e as 4 rotas; aviso `user_email_failed` no cadastro (convite e boas-vindas) e no reenvio; `/api/notifications/` fora da auditoria; prefixo no gateway; Swagger regerado; regras e `GEMINI.md`.
- **Arquivos alterados:** em `api.auth`: `domain/notification.go`, `repository/notification_repository.go`, `service/{notification_service,user_email_notice,user_service}.go`, `handlers/{notifications,users}.go`, `routes/routes.go`, `main.go`; `api.gateway/main.go` e `docs/`; `common/middlewares/logger.go`; testes; `.claude/rules/{notificacoes,banco,auditoria}.md`, `CLAUDE.md`, `GEMINI.md`, `PROXIMA_VERSAO.md`, `BACKLOG.md`.
- **Decisões de detalhe:** `CreateUser` e `ResendInvite` passaram a receber o ID de quem pede; o aviso também sai quando o link do convite não é gerado; o motivo vai sem endereço, sem sequência com cara de token e sem a senha provisória (a resposta das rotas não mudou).
- **Validação:** `go build work`, `go vet work` e `go test work` sem banco: passaram.
- **Não verificado (depende de Postgres):** `TestNotificacoes_CadaUmSoEnxergaAsSuas`, `TestCadastro_FalhaNoEmailAvisaSoQuemCadastrou`, `TestCadastro_NotificacaoComFalhaNaoImpedeOUsuario` e os testes de convite já existentes (`user_invite_test.go`, ajustados); subida em banco novo e v6.

### Resumo Revisor: rodada 1 (28/12/2026): APROVADO
- **Conferido:** diff do CFG-087 contra a tarefa; critérios 1 a 7. Sem correções.
- **Testes:** `go test` de `common` e `api.auth` com Postgres 15 descartável: passaram; os três testes novos com banco rodaram.
- **Containers (pelo `api.gateway`):** 401 sem sessão nas 4 rotas; ADMIN e DEVELOP não veem nem marcam aviso um do outro (404); `read-all` não afeta o outro; IDs inválidos dão 400 ou 404; teto de 100 com 132 registros; nenhuma escrita em `/api/notifications` em `system_logs`; e-mail não configurado gera o aviso só para quem pediu (cadastro e reenvio).
- **Banco:** novo e v6 (código do `809616e`, depois o atual por cima): só surge a tabela `notifications`, com o índice; contagens das demais tabelas iguais.
- **Risco:** o filtro mantém "e-mail não configurado", "autenticação recusada pelo servidor" e erros de conexão, e tira o endereço.
- **Observações (não bloqueiam):** com erro 422 do `api.core`, o motivo aparece duas vezes na mensagem, com o prefixo técnico "api.core recusou o envio (HTTP 422)" (`common/internalmail/client.go` junta `message` e `error`, iguais; vem de antes e já aparece na resposta do cadastro); o `api.auth` não tem Unit of Work, e o serviço grava direto pelo repository, como os demais dele.
- **Não verificado:** falha real de um servidor SMTP (mensagens só simuladas), envio bem-sucedido em execução (coberto por teste), tela, build, vet e testes do `api.core`.

### Correções do PO: rodada 1 (28/12/2026)
- **P1.1** `common/internalmail/client.go`: o motivo da falha de e-mail aparece repetido e com texto técnico ("api.core recusou o envio (HTTP 422): X: X"). Esperado: para quem usa (aviso do sininho e resposta do cadastro e do reenvio), só o motivo, uma vez, sem nome de serviço nem código HTTP: "O e-mail para Maria não foi enviado: o endereço do sistema não está configurado (Configurações > E-mail do sistema). Use ...". Serviço fora do ar: "o serviço de e-mail está indisponível no momento". O detalhe técnico continua no log do servidor.

### Resumo Executor: rodada 2 (28/12/2026)
- **P1.1:** corrigido. `internalmail` devolve `SendError` só com o motivo, uma vez; status HTTP, caminho e erro de rede vão para o log. 401, 403, 404 e resposta sem texto viram "serviço indisponível". Vale para recuperação, convite e boas-vindas. No aviso, "O ..." inicial vira minúscula. A limpeza de segredos continua.
- **Arquivos alterados:** `common/internalmail/{client,client_test}.go`, `api.auth/internal/service/{user_email_notice,notification_service_test,user_invite_test}.go`.
- **Validação:** `go build work`, `go vet work` e `go test` de `common` e `api.auth` sem banco: passaram.
- **Não verificado:** testes com Postgres e servidor SMTP real.

### Resumo PO: rodada 2 (28/12/2026): LIBERADA PARA TESTE
- P1.1 conferido pelo PO no código e com os testes dos pacotes alterados, sem nova passagem pelo Revisor (mudança só de texto).
- Roteiro com a tela: reiniciar o backend; sininho sem avisos; desativar o e-mail do sistema e cadastrar um usuário; ler o aviso, clicar e reenviar; marcar todas; outro usuário não vê; celular, temas e teclado.

### Resumo PO: rodada 2 (28/12/2026): CONCLUÍDA
- Roteiro testado e aprovado pelo usuário em 28/12/2026.
