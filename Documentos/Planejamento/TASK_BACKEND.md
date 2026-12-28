# Tarefa de backend: registro de acessos (login, falha de login e saída)

- **Sprint:** 2
- **Situação:** Concluída (rodada 1)
- **ID:** CFG-072
- **Escrita em:** 28/12/2026
- **Área:** `Backend/`, mais `.claude/rules/auditoria.md` e `GEMINI.md`
- **Depende de:** nada. A tela é a `TASK_FRONTEND.md`, feita ao mesmo tempo com o contrato abaixo. Sem mudança de banco, rota ou permissão.

## Objetivo

Gravar em `system_logs` cada entrada, falha de entrada e saída, com data, hora e IP, para consulta na tela de Auditoria.

## Situação atual

`/api/auth/*` fica fora do `LoggerMiddleware`, que também ignora respostas a partir de 400. `users.last_login` guarda só o último acesso. `system_logs` nunca é apagada, o que já atende ao prazo mínimo de 6 meses.

## Contrato (vale para as duas tarefas)

| Evento | `action` | `user_id` | `username` | `details.reason` |
|---|---|---|---|---|
| Entrou | `LOGIN /api/auth/login` | da conta | da conta | ausente |
| Falha | `LOGIN_FAILED /api/auth/login` | da conta, se existir | da conta, se existir | `invalid_password`, `inactive_user` ou `unknown_user` |
| Saiu | `LOGOUT /api/auth/logout` | da sessão | da sessão | ausente |

`entity_type` é `auth` nos três, e `entity_id` fica vazio. O filtro `method` passa a aceitar também `LOGIN`, `LOGIN_FAILED` e `LOGOUT`. A API devolve `reason` dentro de `details`, junto de `changes`, `after` etc.

## Decisões fechadas

1. **Nada do que foi digitado é gravado.** Se a conta não existe, o registro sai sem nome e com `unknown_user`, porque é comum digitar a senha no campo de usuário. Nunca gravar senha, token nem o corpo do pedido.
2. A resposta do login não muda: usuário inexistente e senha errada continuam com a mesma mensagem e o mesmo tempo. O motivo só aparece na Auditoria.
3. `LOGIN` só é gravado quando o login dá certo por completo. Pedido inválido (400), bloqueio por excesso de tentativas (429) e erro interno não geram registro.
4. Renovação de sessão, `/me`, favoritos, troca de empresa ativa e recuperação de senha continuam fora.
5. Gravação em segundo plano, como no `LoggerMiddleware`: falha ao gravar vai para o log do servidor e nunca impede entrar ou sair. Reaproveitar o que já existe (corte de tamanhos, user agent, status), sem duplicar.
6. IP pelo `c.ClientIP()`, igual ao resto da auditoria.
7. O que um usuário `DEVELOP` fez, inclusive falha na conta dele, continua visível só para DEVELOP (regra atual, por `user_id`).

## Fica de fora

Bloqueio de conta por tentativas (CFG-055), limpeza de registros antigos, lista de sessões ativas e registro da recuperação de senha.

## Critérios de aceite

1. Os cinco casos (entrar por usuário e por e-mail, senha errada, conta inexistente, conta inativa, sair) geram exatamente um registro, conforme o contrato.
2. Nenhum texto digitado aparece em `system_logs` nem no log do servidor.
3. Os casos da decisão 3 e as rotas da decisão 4 não geram registro.
4. O filtro por `LOGIN` não traz `LOGIN_FAILED`; os filtros antigos seguem iguais, e valor desconhecido dá 400.
5. Quem não é DEVELOP não vê os acessos de contas DEVELOP.
6. Com a gravação da auditoria falhando, entrar e sair funcionam.
7. Swagger regerado, regra em `auditoria.md` e resumo no `GEMINI.md` (abaixo de 24.000 bytes).

## Divisão dos testes (para não repetir)

- **Executor:** `go build work`, `go vet work`, `go test work` sem banco, e testes automáticos do contrato (os que precisam de banco seguem o padrão do projeto e são ignorados sem `TEST_DATABASE_URL`).
- **Revisor:** critérios 1 a 6 com Postgres descartável.
- **Usuário:** o roteiro na tela e, depois da publicação, se o IP gravado na VM é o de quem acessou.

## Andamento

### Resumo Executor: rodada 1 (28/12/2026)
- **Feito:** `LOGIN`, `LOGIN_FAILED` e `LOGOUT` gravados pelo `api.auth` conforme o contrato (`middlewares.AuthAuditor`, em segundo plano); filtro `method` e `reason` em `details`; Swagger, `auditoria.md` e `GEMINI.md`. A busca do login usa `database.HideQueryValues`: em development o GORM escrevia o texto digitado no log (critério 2). Conta inativa com senha errada sai como `invalid_password`.
- **Arquivos alterados:** `common/middlewares/{logger.go, auth_audit.go}`, `common/database/hide_values.go`, `api.auth/internal/{handlers/auth.go, service/auth_service.go, service/audit_log_service.go, domain/audit_log.go}`, Swagger e cinco arquivos de teste.
- **Validação:** `go build work`, `go vet work` e `go test work` (sem banco) passaram; `go build main.go` dos três serviços, também.
- **Não verificado / avisos:** `api.auth/internal/routes/auth_audit_test.go` (`TestAuditoriaDeSessao` e `..._FalhaAoGravarNaoImpede`: critérios 1 a 4 e 6) precisa de Postgres e nunca rodou. Sem teste próprio: critério 5 (regra por `user_id` inalterada), 429 e o resultado do filtro `LOGIN` no SQL.

### Resumo Revisor: rodada 1 (28/12/2026): APROVADO
- **Conferido:** critérios 1 a 6 com Postgres descartável e o `api.auth` real em development; critério 7 por leitura. Sem correções.
- **Testes:** `common` e `api.auth` passaram com banco, inclusive os dois novos de `internal/routes`. À parte: os 5 casos (um registro cada), 400, 429 (20 gravados, 3 bloqueados sem registro), erro interno e rotas da decisão 4 sem registro; filtro `LOGIN` sem `LOGIN_FAILED`; ADMIN não vê acessos nem falhas de conta DEVELOP; entrar e sair com `system_logs` indisponível; 120 falhas simultâneas sem perda, duplicação nem troca de dados.
- **Texto digitado:** nenhuma ocorrência em `system_logs` nem no log, também com erro, lentidão e queda do banco.
- **Resposta e tempo do login:** iguais aos da versão anterior.
- **IP:** pelo Caddy e pelo gateway, cabeçalho forjado foi ignorado. Direto no gateway o IP pode ser forjado (já era assim); na publicação essa porta não fica exposta.
- **Avisos (já existiam, fora desta tarefa):** em development, o `last_login` salvo no login escreve no log o usuário, o e-mail e o hash da senha da conta (nunca a senha); erro interno no login responde 401, não 500.
- **Não verificado:** detector de corrida do Go (falta `gcc`; conferido por leitura e carga) e o IP real na VM.
- **Ocorrência no teste:** 3 tentativas de login com conta fictícia (`chefe`) foram, por engano, para o gateway local do usuário (porta 4000). Podem aparecer na Auditoria dele como falhas de conta inexistente.

### Resumo PO: rodada 1 (28/12/2026): LIBERADA PARA TESTE
- Roteiro com o usuário, junto com a tela: reiniciar o backend; entrar por usuário e por e-mail; senha errada; conta inexistente; conta inativa; sair; filtros; celular.
- Depois da publicação: conferir na VM se o IP gravado é o de quem acessou.

### Resumo PO: rodada 1 (28/12/2026): CONCLUÍDA
- Roteiro testado e aprovado pelo usuário em 28/12/2026.
