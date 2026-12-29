# Deploy 2026.7.8.0 (interno, não vai para o portal)

Banco: **6 → 7**. Gerado em 29/12/2026. Todos os itens da Sprint 2 foram testados pelo usuário. Os passos detalhados estão no `deploy/README.md`.

## Mudanças de banco

Todas aplicadas pelo `api-auth`, com `DB_AUTO_MIGRATE=true`. Nenhum dado é reescrito.

- **Tabela nova `notifications`** (CFG-087), com índice em `user_id` + `read_at`.
- **`users`** (CFG-088, migração `0006_cfg088_usuarios_indices_parciais.sql`): `username` e `email` passam a ser únicos só entre usuários não excluídos (`idx_users_username` e `idx_users_email`, no lugar das restrições antigas).

Com `DB_AUTO_MIGRATE=false`, `api-auth` e `api-core` recusam subir com o banco atrás da v7 ou com a `0006` pendente, e o sistema responde 502. Suba o `api-auth` uma vez com a variável ligada, confira o log e volte para `false`.

## Configuração no servidor

Nada é obrigatório para subir. As variáveis novas ficam no `deploy/.env`:

| Item | Variáveis | Sem elas |
|---|---|---|
| HTTPS (CFG-043) | `COOKIE_SECURE=true`, `SITE_ADDRESS` com o domínio e `CORS_ALLOWED_ORIGINS` com `https://` | Continua em HTTP |
| Backup diário (CFG-071) | `BACKUP_AGE_PUBLIC_KEY`, `BACKUP_REMOTE`, `BACKUP_PING_URL` e o arquivo `deploy/backup-config/rclone.conf`; opcionais `BACKUP_TIME` e `BACKUP_TZ` | O serviço `backup` sobe, mas não faz cópias |
| Conexões com o banco, por serviço (CFG-076) | `DB_MAX_OPEN_CONNS`, `DB_MAX_IDLE_CONNS`, `DB_CONN_MAX_LIFETIME_MIN`, `DB_CONN_MAX_IDLE_MIN` | Valem 20, 5, 30 e 5 |

- `COOKIE_SECURE=true` só com HTTPS: em HTTP o login não funciona.
- Ao ligar o HTTPS, trocar o **Endereço do sistema** na tela E-mail do sistema.
- A chave privada do backup nunca vai para o servidor.

## Antes de atualizar

- Fazer uma cópia do banco na hora (`lumini-backup agora`, se o backup estiver ligado) e conferir que terminou bem.
- Anotar o valor de `DB_AUTO_MIGRATE` e a versão atual do banco. A `0006` pode já estar aplicada, se o servidor recebeu a `develop` antes do release.

## Depois de atualizar

- Barra de status: "Versão 2026.7.8.0 - BD v7".
- `schema_versions` com a versão 7 e `schema_migrations` com a `0006`.
- `api-auth`, `api-core`, `gateway`, `web`, `postgres` e `backup` no ar, sem reinícios nem erros no log.
- `DB_AUTO_MIGRATE` de volta ao valor anterior.
- Com HTTPS: `https://` responde 200, `http://` redireciona e o login funciona.
- Cache: `index.html` com `no-cache`, arquivos de `/assets/` com cache de um ano e arquivo inexistente em `/assets/` com 404.
- Sininho e tela de Auditoria (com a entrada recém-feita) funcionando.

## Ainda não testado

- A recarga automática da página quando uma versão nova é publicada com o sistema aberto (CFG-074): dispensada pelo usuário por enquanto. Não deu para conferir neste deploy, porque as telas já estavam no servidor; conferir na próxima versão que mudar alguma tela, deixando uma aba aberta.

## Observação

- `common/pkcs12` (CFG-069): a `go-pkcs12` v0.8.0, de onde ela foi copiada, ainda é a mais recente em 29/12/2026.
