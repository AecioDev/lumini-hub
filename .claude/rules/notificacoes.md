---
paths:
  - "Backend/**/*notification*"
  - "Backend/microservices/api.auth/internal/service/user_email_notice.go"
  - "Frontend/src/**/*otification*"
---

# Notificações (sininho)

**Toda rotina nova avalia o uso de notificações** (regra do usuário, 2026-12-29): ao planejar ou desenvolver qualquer funcionalidade, veja se alguém precisa ser avisado de algo que não verá na própria tela (falha ou fim de um processo em segundo plano, prazo ou vencimento, pendência que depende de outra pessoa). Se sim, a rotina já sai com o aviso, na mesma tarefa; se não, registre em uma linha que não precisa. Não avise o que a tela já mostrou a quem fez a ação. A tarefa diz quem recebe, quando, o texto, o `level` e o `link`.

**Notificações** (CFG-087, 2026-12-28): avisos para um usuário específico, na tabela `notifications` do `api.auth` (sem FK em `user_id`; vazio em `read_at` = não lida). Quem quiser avisar alguém usa `NotificationService.Notify` (`api.auth/internal/service`), **nunca a tabela direto**: ele corta `type` (50), `title` (150) e `message` (500), só aceita `level` `info`, `success`, `warning` ou `error` e `link` vazio ou caminho interno começando com uma única `/`. A mensagem nunca leva senha, token nem link de convite; texto de erro externo passa antes por `safeEmailFailureReason`. Falha ao notificar só vai para o log e **nunca desfaz nem atrapalha a ação principal** (chame depois dela, fora da transação). Outros serviços ainda não criam avisos.

Rotas (`/api/notifications`, só com sessão, sem permissão; o destinatário vem sempre da sessão, nunca do pedido): `GET ?page&limit` (mais nova primeiro, teto de 100), `GET /unread-count`, `PUT /:id/read` (de outro usuário ou inexistente: 404) e `PUT /read-all`. Ficam fora da auditoria.

Primeiro uso: e-mail de `POST /users` ou `POST /users/:id/invite` que falha no envio em segundo plano (ou o link que não pôde ser gerado) gera um aviso `user_email_failed` para quem fez o pedido; e-mail enviado não gera nada.
