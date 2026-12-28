# Tarefa de backend: e-mail depois do cadastro, tempos limite e log do login

- **Sprint:** 2
- **Situação:** Concluída (rodada 2)
- **IDs:** CFG-077 (e-mail e tempos limite) e CFG-086 (log do login)
- **Escrita em:** 28/12/2026
- **Área:** `Backend/`, mais `.claude/rules/` e `GEMINI.md`
- **Depende de:** CFG-087 (notificações), em commit no `39aaa16`. A tela é a `TASK_FRONTEND.md`, feita ao mesmo tempo com o contrato abaixo. Sem mudança de banco.

## Objetivo

O cadastro de usuário responde na hora e o e-mail sai depois. Se falhar, quem cadastrou é avisado no sininho. Nenhuma resposta é cortada no meio de um envio.

## Situação atual

- `POST /users` e `POST /users/:id/invite` só respondem depois do e-mail. O servidor corta a resposta em 10 s (`SERVER_WRITE_TIMEOUT`), e o envio pode levar 40 s: em `common/mail`, até 20 s para conectar e mais 20 s para enviar.
- O corte também vale entre os serviços: se o `api.core` levar mais de 10 s, o `api.auth` recebe erro de um e-mail que pode ter saído.
- No login, `s.db.Save(&user)` regrava o usuário inteiro só para guardar o `last_login`. Em desenvolvimento, o log mostra usuário, e-mail e hash da senha.

## Contrato (vale para as duas tarefas)

| Rota | Resposta |
|---|---|
| `POST /users` | 201 logo depois de gravar, sem esperar o e-mail. `email_sent` e `email_error` **deixam de existir** |
| `POST /users/:id/invite` | 200, "Convite em envio", sem esperar o e-mail. Usuário inexistente, inativo ou que já entrou: igual a hoje. Falha ao gerar o link: 500 |
| E-mails de teste (sistema e empresa) | Continuam esperando o resultado, agora por até 25 s, sem corte |

## Decisões fechadas

1. O envio do convite e das boas-vindas vai para segundo plano, com o mecanismo que a recuperação de senha já usa (`dispatch`). O link do convite é gerado antes de responder.
2. Falha no envio, ou na geração do link durante o cadastro, gera a notificação do CFG-087, com o mesmo texto e os mesmos cuidados. E-mail enviado não gera nada.
3. A senha provisória continua só em memória, até o fim do envio. Um `panic` no envio não derruba o serviço.
4. Sem fila e sem nova tentativa: se o serviço reiniciar no meio do envio, o e-mail se perde. Aceito pelo usuário; fila fica para quando houver cobranças e notas.
5. O envio SMTP inteiro, da conexão ao fim, dura no máximo 20 s. As rotas que esperam um envio (testes e rotas internas de e-mail do `api.core`) ganham prazo de resposta próprio, de 25 s no serviço e um pouco maior no `api.gateway`, sem aumentar o prazo geral de 10 s das outras. Conferir se o prazo por rota funciona através do `gin` e do `LoggerMiddleware`, que troca o `ResponseWriter`.
6. **CFG-086:** o login grava só a coluna `last_login`, sem mexer em `updated_at` nem nos relacionamentos. Nenhum dado da conta aparece no log do login. Falha nessa gravação vai para o log e não impede a entrada.

## Fica de fora

Fila no banco, reenvio automático, mudança no prazo geral dos servidores, e a edição ou exclusão de quem nunca entrou (CFG-088).

## Critérios de aceite

1. Com servidor de e-mail lento (15 s) ou fora do ar, `POST /users` e o reenvio respondem em menos de 2 s, com o usuário e as permissões do perfil gravados.
2. Lento, mas com sucesso: o e-mail sai uma vez e nenhum aviso falso aparece. Com falha: um aviso, só para quem pediu.
3. E-mail de teste com servidor de 15 s responde com sucesso, também pelo gateway. Servidor que nunca responde: erro claro em até 25 s.
4. As demais rotas seguem com o prazo de 10 s.
5. No login, o log em desenvolvimento não traz usuário, e-mail nem hash; `last_login` é gravado e `updated_at` não muda.
6. Swagger regerado; `email.md`, `notificacoes.md` e `GEMINI.md` em dia (este abaixo de 24.000 bytes).

## Divisão dos testes (para não repetir)

- **Executor:** `go build work`, `go vet work`, `go test work` sem banco e testes automáticos das decisões.
- **Revisor:** critérios 1 a 5, com Postgres descartável e um servidor SMTP falso, lento e com erro.
- **Usuário:** o roteiro na tela.

## Andamento

### Resumo Executor: rodada 1 (28/12/2026)
- **Feito:** convite e boas-vindas em segundo plano (link gerado antes; falha vira notificação; `panic` contido); `email_sent`/`email_error` removidos; reenvio responde "Convite em envio" e dá 500 se o link falhar; SMTP inteiro em 20 s; prazo por rota (25 s nos e-mails de teste e rotas internas, 28 s no gateway, via `common/httpdeadline` e `Unwrap` na auditoria); login grava só `last_login`, e a auditoria de sessão vai para o log sem valores; Swagger, regras e `GEMINI.md`.
- **Além do pedido:** falha no `QUIT` depois de a mensagem aceita não conta como erro (evita aviso falso); estouro do prazo SMTP ganhou texto "o servidor ... não respondeu em 20s".
- **Arquivos alterados:** `common/` (`httpdeadline/` novo, `mail/mail.go`, `middlewares/audit_changes.go` e `auth_audit.go`, `internalmail/client.go`); `api.auth` (`service/`: `auth_service`, `password_reset_service`, `user_service`, `user_email_notice`; `handlers/users.go`; `domain/user.go`); `api.core/internal/routes/routes.go`; `api.gateway` (`main.go`, `docs/`); testes; `.claude/rules/` (`email`, `notificacoes`, `frontend`); `GEMINI.md`.
- **Validação:** `go build work`, `go vet work` e `go test work` sem banco: OK.
- **Não verificado / avisos:** dependem de Postgres (ignorados aqui): `routes/login_log_test.go` (CFG-086), `service/user_invite_test.go` e `TestCadastro_*` de `notification_service_test.go`. SMTP lento ponta a ponta (critérios 1 a 3) não rodado. No reenvio, mantive o aviso no sininho também quando o link não é gerado (já era assim; a decisão 2 só cita o cadastro).

### Resumo Revisor: rodada 1 (28/12/2026): APROVADO
- **Conferido:** diff de `Backend/`, regras, `GEMINI.md` (21.787 bytes), Swagger e `PROXIMA_VERSAO.md`. Testes de `common` e `api.auth` com Postgres descartável: OK, com o de log do login e os `TestCadastro_*` executados; `TestEmail_*` do `api.core`: OK.
- **Critérios 1 a 5 (pelo gateway, SMTP falso):** cadastro e reenvio em menos de 0,25 s em todos os modos, com as 63 permissões do perfil; normal, lento (15 s) e `QUIT` lento: um e-mail por pedido e nenhum aviso; senha recusada, fora do ar e sem resposta: um aviso por pedido, só para quem pediu; e-mail de teste de 15 s com sucesso (sistema e empresa) e sem resposta com erro em 20 s; rota comum presa por 13 s é cortada pelo prazo de 10 s, na mesma conexão de uma rota de e-mail; login sem usuário, e-mail ou hash no log, `updated_at` igual. Senha provisória e link fora dos logs, de `system_logs` e das notificações. Dois reenvios seguidos: só o último link vale.
- **Observações, sem correção (não bloqueiam):** (a) dois reenvios exatamente simultâneos deixam 2 links válidos (`createToken`, anterior a esta tarefa): sugiro item de backlog; (b) com o servidor fora do ar o motivo sai genérico ("Não foi possível concluir a operação"); (c) sem resposta, o motivo no sininho e no teste repete o nome do servidor e mostra endereços de rede internos (`read tcp ... i/o timeout`).
- **Não verificado:** tela; SMTP com TLS/STARTTLS; `panic` e reinício no meio do envio pelo ambiente (o `panic` só pela leitura e pela suíte); suíte inteira, build e vet do `api.core`.

### Correções do PO: rodada 1 (28/12/2026)
- **P1.1** Texto do motivo quando o servidor de e-mail falha, igual no sininho e no e-mail de teste, sem endereço de rede nem termo técnico (o detalhe continua no log do servidor):
  - fora do ar, recusando conexão ou nome não encontrado: "não foi possível conectar ao servidor de e-mail smtp.exemplo.com:587" (hoje sai "Não foi possível concluir a operação");
  - sem resposta no prazo: "o servidor de e-mail smtp.exemplo.com:587 não respondeu a tempo" (hoje repete o nome e mostra `read tcp ... i/o timeout`);
  - senha recusada e demais respostas do servidor: como hoje.
- Reenvios simultâneos do convite deixando dois links válidos: já existia, fica para o CFG-088.

### Resumo Executor: rodada 2 (28/12/2026)
- **P1.1:** corrigido. A causa era o marcador `dial tcp` da tradução de erros de banco. `mail.NetworkError` dá o texto ao usuário só com o servidor configurado; o detalhe vai para o log do `api.core`; `response_dberror.go` não mudou. A limpeza do motivo no `user_email_notice.go` deixa de mascarar nome de servidor longo. Conexão que cai no meio: "a conexão com o servidor de e-mail X foi interrompida".
- **Validação:** `go build work`, `go vet work`, testes de `common` e `api.auth` e os de e-mail do `api.core`, sem banco: OK.

### Resumo PO: rodada 2 (28/12/2026): LIBERADA PARA TESTE
- P1.1 conferido pelo PO no código e com os testes dos pacotes alterados, sem nova passagem pelo Revisor. A limpeza de segredos do aviso continua escondendo token, link e senha.
- Roteiro com a tela: reiniciar o backend; cadastrar com e-mail certo e com a porta errada; reenviar; e-mail de teste nos dois casos; permissões do novo usuário; log do login.

### Resumo PO: rodada 2 (28/12/2026): CONCLUÍDA
- Testada e aprovada pelo usuário em 28/12/2026. A notificação que não tinha chegado era do teste: a empresa usava e-mail próprio, sem falha. Com a porta errada nela, o aviso chegou.
