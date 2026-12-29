# Próxima versão

Alterações feitas desde o último envio ao servidor. O Claude acrescenta uma linha aqui ao terminar cada tarefa. Quando você enviar a versão, peça o release: o Claude lê este arquivo, gera `releases/Release_<versão>.md` e zera esta lista.

- **Versão prevista:** a definir (próxima publicação: patch ou nova sequência se não mexer no banco; versão do banco +1 se mexer)
- **Última versão gerada:** `2026.6.7.0` (versão do banco 6), release em `releases/Release_2026.6.7.0.md`. Publicada e conferida no ambiente de testes em 27/12/2026.
- **Formato:** `ano.versao_do_banco.sequencia_versao.sequencia_patch`. A versão do banco sobe uma unidade por **publicação** que contém mudanças de banco (quantas tabelas, campos ou triggers forem, na mesma publicação conta uma só); a seção "Mudanças que afetam o banco" abaixo lista o que mudou nessa versão.

## Mudanças que afetam o banco ou a configuração do servidor

- **CFG-043** (deploy e backend, testado em 29/12/2026, na VM): o sistema passa a poder abrir em HTTPS por um domínio, sem mudança de banco. Variável nova `COOKIE_SECURE` (`true`/`false`; vazia vale `true` só com `APP_ENV=production`), repassada no `docker-compose.prod.yml`. Para ligar, no `deploy/.env`: `SITE_ADDRESS` com o domínio, `CORS_ALLOWED_ORIGINS` com `https://` e `COOKIE_SECURE=true` (o `APP_ENV` não muda), e acertar o **Endereço do sistema** na tela E-mail do sistema. Passo a passo em "HTTP, domínio e HTTPS" no `deploy/README.md`.

- **CFG-087** (backend e frontend, testado em 28/12/2026): **esta versão tem mudança de banco**: tabela nova `notifications` (a versão do banco sobe no release). Criada sozinha no boot com `DB_AUTO_MIGRATE` ligado; sem configuração nova.

- **Ao atualizar um servidor com `DB_AUTO_MIGRATE=false`**: ligar (`true`) antes de subir esta versão e desligar depois, se for o caso. Desligado, o `api-auth` e o `api-core` recusam subir com a migração `0006` pendente e o sistema responde 502 (aconteceu na VM de teste em 29/12/2026).

- **CFG-088** (backend e frontend, testado em 28/12/2026): **tem mudança de banco**: o nome de usuário e o e-mail passam a ser únicos só entre os usuários não excluídos (migração `0006`, aplicada no boot; a versão do banco sobe no release). Sem configuração nova.

- **CFG-071** (deploy, testado em 29/12/2026): backup diário do banco, sem mudança de banco. Serviço novo `backup` no `docker-compose.prod.yml`: cópia às 3h de Brasília, criptografada, guardada na VM e num destino externo (7 mais recentes em cada um), com aviso por serviço externo quando falhar. Para ligar: `BACKUP_AGE_PUBLIC_KEY`, `BACKUP_REMOTE`, `BACKUP_PING_URL` (e, se quiser mudar o horário ou o fuso, `BACKUP_TIME` e `BACKUP_TZ`) no `deploy/.env`, mais o arquivo `deploy/backup-config/rclone.conf`. Sem isso o sistema sobe normalmente, sem backup. Passo a passo em "Backup e restauração" no `deploy/README.md`.

- **CFG-076** (backend, testado em 28/12/2026): limite de conexões com o banco, por serviço, sem mudança de banco. Variáveis opcionais `DB_MAX_OPEN_CONNS` (20), `DB_MAX_IDLE_CONNS` (5), `DB_CONN_MAX_LIFETIME_MIN` (30) e `DB_CONN_MAX_IDLE_MIN` (5), repassadas no `docker-compose.prod.yml`; nenhum `.env` precisa mudar.

## Novidades e melhorias

- **CFG-075** (deploy, testado em 29/12/2026, na VM): o navegador guarda os arquivos das telas e não os baixa de novo, e sempre confere se há versão nova; arquivo inexistente em `/assets/` passa a responder 404. Sem mudança de banco nem de configuração (basta recompilar a imagem na atualização).

- **CFG-070** (backend e frontend, testado em 29/12/2026): Clientes, Fornecedores e Empresas mostram quem cadastrou e quem fez a última alteração, com data e hora, e um atalho para o histórico do registro na Auditoria (para quem pode vê-la). Sem mudança de banco nem de configuração.

- **CFG-088** (backend e frontend, testado em 28/12/2026): enquanto o usuário não fizer o primeiro acesso, dá para corrigir o nome de usuário e excluir o cadastro; depois, o caminho é desativar. O nome do usuário passa a ser gravado com as iniciais maiúsculas, como em clientes e fornecedores.

- **CFG-077** (backend e frontend, testado em 28/12/2026): o cadastro de usuário e o reenvio do convite respondem na hora e o e-mail sai depois (se falhar, quem pediu é avisado no sininho); as chamadas passam a ter tempo limite, com mensagem clara, e o e-mail de teste não é mais cortado. Sem mudança de banco nem de configuração.

- **CFG-087** (backend e frontend, testado em 28/12/2026): o sininho do cabeçalho mostra as notificações do usuário, com a contagem de não lidas; quem cadastra um usuário (ou reenvia o convite) é avisado quando o e-mail não sai.

- **CFG-072** (backend e frontend, testado em 28/12/2026; IP conferido na VM em 29/12/2026): a tela de Auditoria passa a mostrar as entradas, as tentativas de entrada que falharam (com o motivo) e as saídas, com data, hora e IP, e permite filtrar por elas. Sem mudança de banco nem de configuração.

- **CFG-073** (backend, testado em 28/12/2026): as listas devolvem no máximo 100 registros por vez.

- **CFG-074** (frontend, testado em 28/12/2026): o sistema abre mais rápido, baixando cada tela só quando ela é aberta; se uma versão nova for publicada com a aba aberta, a página se atualiza sozinha, e sem conexão aparece um aviso com "Tentar novamente".
- **CFG-078** (frontend, testado em 28/12/2026): os ícones do menu passaram a vir junto com o sistema, sem depender de um serviço da internet.

## Correções

- **CFG-086** (backend, testado em 28/12/2026): o log do servidor não mostra mais dados da conta no login, e entrar no sistema grava só o último acesso.

## Interno (não afeta o servidor)

(nenhuma)
