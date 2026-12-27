# Deploy (Docker + Caddy)

Sobe o Lumini numa VM só: Postgres, `api.auth`, `api.core`, gateway e o frontend servido pelo Caddy
(que também faz proxy de `/api` para o gateway). Só o Caddy expõe portas (80/443). O
`api.integrations` fica fora por padrão (profile `integrations`): o acesso ao SQL Server legado vai
virar uma aplicação separada, no servidor do cliente.

## Primeiro acesso (banco vazio)

Não há script de banco: os serviços criam as tabelas sozinhos (`DB_AUTO_MIGRATE=true`, o padrão) e o
`api.auth` semeia o catálogo de permissões, o perfil `ADMIN` (com as permissões que ele recebe) e o menu.

1. Na VM, com Docker instalado, clone o repositório e entre nele.
2. Crie o `deploy/.env` a partir do `deploy/.env.example` e preencha:
   `DB_PASSWORD`, `JWT_SECRET`, `CERTIFICATE_ENCRYPTION_KEY` (veja os comandos `openssl` no próprio
   arquivo), `CORS_ALLOWED_ORIGINS` (o endereço público) e `BOOTSTRAP_ADMIN_PASSWORD` (8 a 72 caracteres,
   uma senha forte). Proteja o arquivo: `chmod 600 deploy/.env`. Nunca o commite.
3. Suba tudo:
   ```bash
   docker compose -f deploy/docker-compose.prod.yml --env-file deploy/.env up -d --build
   ```
4. Abra o endereço da VM e entre com o usuário `admin` (ou o `BOOTSTRAP_ADMIN_USERNAME` que você definiu)
   e a senha do `BOOTSTRAP_ADMIN_PASSWORD`.
5. Num banco novo ainda não existe nenhuma empresa. O sistema mostra o seletor de empresa com o botão
   **Cadastrar Empresa**: cadastre a primeira e o acesso segue direto para o sistema.
6. **Remova `BOOTSTRAP_ADMIN_PASSWORD` do `deploy/.env`** e recrie o container do `api-auth`
   (`docker compose ... up -d api-auth`). A senha só é lida no primeiro boot, e deixá-la no arquivo é
   risco desnecessário.

O admin só é criado se a tabela de usuários estiver vazia e a senha estiver definida. Reiniciar não o
duplica nem muda a senha. Sem a senha, nenhum usuário é criado (há um aviso no log do `api-auth`).

## Atualizar a versão

Com o backup ligado, faça antes uma cópia na hora (ver "Backup e restauração").

```bash
git pull
docker compose -f deploy/docker-compose.prod.yml --env-file deploy/.env up -d --build
```

Permissões novas criadas no código entram no banco (e no perfil `ADMIN`, exceto as do módulo `Develop`) no
boot seguinte, sem tocar nas que já existem nem nos ajustes feitos pelo operador.

## Backup e restauração

O serviço `backup` faz uma cópia do banco por dia (3h de Brasília, por padrão), confere, criptografa e
envia para fora da VM. Ficam as **7 cópias mais recentes** na VM e as 7 no destino externo; cópias feitas
na hora também contam. Enquanto não for configurado, ele só diz no log o que falta, e o resto do sistema
funciona normalmente.

**Guarde em local separado** (um gerenciador de senhas, por exemplo), nunca na VM nem na conta onde ficam
as cópias:

- a **chave privada do backup**: sem ela, nenhuma cópia abre;
- a **`CERTIFICATE_ENCRYPTION_KEY`** do `deploy/.env`: sem ela, os certificados e as senhas de SMTP do banco
  restaurado não abrem. O `deploy/.env` não entra na cópia.

### Ligar pela primeira vez

No PC (Windows, PowerShell, com o Docker aberto), a partir da raiz do repositório:

1. Compile a imagem e gere o par de chaves:
   ```powershell
   docker build -t lumini-backup deploy/backup
   mkdir C:\lumini-backup
   docker run --rm --network none -v "C:\lumini-backup:/dados" lumini-backup gerar-chave
   ```
   A chave **pública** aparece na tela (é longa, com cerca de 2.000 caracteres: copie inteira, numa linha só); a **privada** fica em
   `C:\lumini-backup\lumini-backup-chave-privada.txt`. Guarde a privada agora, como explicado acima.
2. Crie um aplicativo no Dropbox (App Console, **Create app**), com acesso **App folder**, que só enxerga a
   própria pasta. Em **Permissions**, marque `account_info.read`, `files.metadata.write`,
   `files.content.write`, `files.content.read` e `sharing.write` e confirme em **Submit**. Em **Settings**,
   acrescente `http://localhost:53682/` em **Redirect URIs** e copie a **App key** e a **App secret**.
3. Autorize o acesso com o rclone (`winget install Rclone.Rclone`):
   ```powershell
   rclone --config C:\lumini-backup\rclone.conf config
   ```
   Escolha **n** (novo), nome `dropbox`, tipo `dropbox`, `client_id` = App key, `client_secret` = App secret,
   e aceite o padrão no resto. O navegador abre para você autorizar. O `rclone.conf` é uma credencial.
4. Crie o aviso num serviço como o Healthchecks.io: agendamento `0 3 * * *`, fuso `America/Sao_Paulo`,
   tolerância de 1 hora. Copie o endereço de ping. O sistema chama esse endereço quando a cópia termina bem
   e o mesmo endereço com `/fail` quando falha; se nada chegar, o serviço manda o e-mail.

Na VM, a partir da raiz do repositório:

5. Copie o `rclone.conf` para a sua pasta na VM (por `scp`) e instale-o. O dono 70 é o usuário do container:
   ```bash
   sudo install -d -o 70 -g 70 deploy/backup-config
   sudo install -o 70 -g 70 -m 600 ~/rclone.conf deploy/backup-config/rclone.conf
   rm ~/rclone.conf
   ```
6. Preencha no `deploy/.env` as variáveis `BACKUP_*` do `deploy/.env.example`. Exemplo de destino:
   `BACKUP_REMOTE=dropbox:homologacao`. Use **uma pasta por VM**: duas VMs na mesma pasta apagariam as
   cópias uma da outra.
7. Suba o serviço, faça a primeira cópia e confira:
   ```bash
   docker compose -f deploy/docker-compose.prod.yml --env-file deploy/.env up -d --build backup
   docker compose -f deploy/docker-compose.prod.yml --env-file deploy/.env exec backup lumini-backup agora
   ```
   A última linha deve ser `Sinal de sucesso enviado`. Confira também o arquivo no Dropbox e o sinal no
   serviço de aviso, e depois **teste a restauração** (abaixo).

### No dia a dia

```bash
docker compose -f deploy/docker-compose.prod.yml --env-file deploy/.env exec backup lumini-backup agora    # copiar na hora
docker compose -f deploy/docker-compose.prod.yml --env-file deploy/.env exec backup lumini-backup listar   # ver as cópias
docker compose -f deploy/docker-compose.prod.yml --env-file deploy/.env logs --tail 50 backup              # ver o que aconteceu
```

### Testar a restauração (no PC)

A chave privada não vai para a VM. Baixe uma cópia do Dropbox para `C:\lumini-backup`, onde está a chave, e
rode no PowerShell (compile a imagem antes, como no passo 1, se ela não existir):

```powershell
docker run --rm --network none -v "C:\lumini-backup:/dados" lumini-backup testar-restauracao
```

O comando usa a cópia mais recente da pasta (ou a que você indicar pelo nome, no fim), restaura num Postgres
descartável, sem rede, e mostra a versão do banco e os registros de cada tabela. Nenhum banco existente é
tocado, e o descartável some no fim. Repita de tempos em tempos: cópia nunca testada não é garantia.

### Restaurar de verdade

A cópia **nunca** é restaurada por cima do banco em uso: ela vai para um banco novo, e a troca só acontece
depois de conferida. Tudo o que foi gravado depois da cópia não estará no banco restaurado. O código na VM
precisa ser da mesma versão da cópia ou mais novo.

1. No PC, com a cópia e a chave em `C:\lumini-backup`, descriptografe e envie à VM por `scp`:
   ```powershell
   docker run --rm --network none -v "C:\lumini-backup:/dados" lumini-backup abrir
   scp C:\lumini-backup\lumini_AAAA-MM-DD_HHMMSS.dump usuario@servidor:restaurar.dump
   ```
   O arquivo `.dump` **não tem criptografia**: ele é apagado no passo 6.
2. **VM nova:** instale como em "Primeiro acesso", com a **mesma `CERTIFICATE_ENCRYPTION_KEY`** de antes no
   `deploy/.env`, mas suba só o banco (`up -d postgres`). **Mesma VM:** se o banco atual ainda abre, guarde
   antes uma cópia dele (`lumini-backup agora`).
3. Na VM, restaure num banco novo e confira a versão:
   ```bash
   dc() { docker compose -f deploy/docker-compose.prod.yml --env-file deploy/.env "$@"; }
   dc exec -T postgres sh -c 'createdb -U "$POSTGRES_USER" restaurado'
   dc exec -T postgres sh -c 'pg_restore -U "$POSTGRES_USER" --exit-on-error --no-owner --no-privileges -d restaurado' < ~/restaurar.dump
   dc exec -T postgres sh -c 'psql -U "$POSTGRES_USER" -d restaurado -c "SELECT * FROM schema_versions ORDER BY id"'
   ```
   Se algo der erro aqui, pare: o banco em uso não foi alterado.
4. Pare o sistema e troque os bancos. O anterior fica guardado como `antes_da_restauracao`:
   ```bash
   dc stop gateway api-auth api-core api-integrations backup
   dc exec -T postgres sh -c 'psql -U "$POSTGRES_USER" -d postgres -v ON_ERROR_STOP=1 \
     -c "ALTER DATABASE \"$POSTGRES_DB\" RENAME TO antes_da_restauracao" \
     -c "ALTER DATABASE restaurado RENAME TO \"$POSTGRES_DB\""'
   ```
5. Suba tudo (`dc up -d --build`), entre no sistema e confira os dados.
6. Apague os arquivos sem criptografia: `rm ~/restaurar.dump` na VM e o `.dump` em `C:\lumini-backup` no PC.
7. Só depois de ter certeza, apague o banco anterior:
   ```bash
   dc exec -T postgres sh -c 'dropdb -U "$POSTGRES_USER" antes_da_restauracao'
   ```

Se os dados foram estragados e o sistema continuou no ar, separe logo uma cópia boa em outra pasta: as cópias
novas, já com o problema, empurram as antigas para fora das 7.

## `DB_AUTO_MIGRATE=false` (produção com dados reais)

Com a flag desligada nenhum serviço migra e o `api.auth` não semeia nada. O catálogo de permissões e o
menu **não** são aplicados sozinhos: aplique-os por outro meio (por exemplo, subindo uma vez com a flag
ligada). O `api.integrations`, se estiver no ar, ainda precisa que a tabela `integration_configs` exista.

Com a flag desligada, cada serviço também **confere a versão do banco** (tabela `schema_versions`) e se recusa a subir se o banco estiver atrás do que o código exige, ou se não tiver versão registrada, com uma mensagem dizendo o que fazer. Para atualizar o banco: suba uma vez o `api-auth` com `DB_AUTO_MIGRATE=true`; ele migra, semeia e registra a nova versão. Depois volte a flag para `false`.

## HTTP, domínio e HTTPS

Sem domínio, o acesso é por IP em HTTP (`SITE_ADDRESS=:80`, `APP_ENV=staging`). Os cookies de login só
ganham o atributo `Secure` com `APP_ENV=production`, o que exige HTTPS. Com um domínio apontando para a
VM, troque `SITE_ADDRESS` pelo domínio (o Caddy emite o certificado sozinho), ajuste
`CORS_ALLOWED_ORIGINS` para `https://seu-dominio` e use `APP_ENV=production`.

## Notas de infraestrutura (OCI)

- VM `VM.Standard.A1.Flex` (Ampere, arm64): as imagens são compiladas na própria VM.
- Portas 80 e 443 liberadas na Security List da VCN e no iptables do Ubuntu.
- A chave SSH da VM fica fora do repositório.
