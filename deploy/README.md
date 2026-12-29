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

As cópias vão para o **Cloudflare R2**. Siga na ordem. Os passos 1 a 7 são no PC (Windows, PowerShell, com o
Docker aberto) e os passos 8 a 10 na VM (bash). Os comandos rodam na **raiz do repositório**, e não dentro de
`Backend` ou de outra pasta.

**No PC:**

1. Compile a imagem e gere o par de chaves:
   ```powershell
   docker build -t lumini-backup deploy/backup
   mkdir C:\lumini-backup
   docker run --rm --network none -v "C:\lumini-backup:/dados" lumini-backup gerar-chave
   ```
   A chave **privada** fica em `C:\lumini-backup\lumini-backup-chave-privada.txt`: guarde-a agora, como explicado
   acima. A **pública** aparece na tela; não precisa copiar, ela vai por arquivo no passo 7.
2. No painel da Cloudflare, em R2, crie um **bucket** privado, classe **Standard**. Use **um bucket por VM**:
   duas VMs no mesmo lugar apagariam as cópias uma da outra.
3. Crie o **token** de acesso: na página principal do R2, em **API Tokens**, **Manage** (e **não** na página
   geral de tokens da conta). Permissão **Object Read & Write**, limitado a esse bucket, sem expiração. Copie a
   Access Key ID, a Secret Access Key e o endereço (endpoint). O segredo **aparece uma vez só**.
4. Crie o `rclone.conf` (não precisa instalar o rclone). Troque os três valores em maiúsculas; o `endpoint`
   leva `https://` e **não** leva o nome do bucket:
   ```powershell
   Set-Content -Encoding ascii C:\lumini-backup\rclone.conf -Value '[r2]',
     'type = s3',
     'provider = Cloudflare',
     'access_key_id = SUA_ACCESS_KEY_ID',
     'secret_access_key = SUA_SECRET_ACCESS_KEY',
     'endpoint = https://ID_DA_CONTA.r2.cloudflarestorage.com',
     'region = auto',
     'acl = private',
     'no_check_bucket = true'
   ```
   Esse arquivo é uma credencial.
5. Teste o acesso antes de ir para a VM (troque `BUCKET` pelo nome do bucket). Deve terminar com `ACESSO OK`:
   ```powershell
   docker run --rm --entrypoint sh -v "C:\lumini-backup:/config" lumini-backup -c 'echo teste | rclone rcat r2:BUCKET/teste.txt && rclone lsf r2:BUCKET && rclone deletefile r2:BUCKET/teste.txt && echo ACESSO OK'
   ```
6. Crie o aviso num serviço como o Healthchecks.io: agendamento `0 3 * * *`, tolerância de 1 hora e fuso
   `America/Sao_Paulo`. O fuso do aviso tem de ser **o mesmo do `BACKUP_TZ`** da VM; se forem diferentes,
   chega um alarme falso todo dia. Copie o endereço de ping. O sistema chama esse endereço quando a cópia
   termina bem e o mesmo endereço com `/fail` quando falha; se nada chegar, o serviço manda o e-mail.
7. Envie para a VM o `rclone.conf` e a chave pública (troque o caminho da chave SSH e o servidor):
   ```powershell
   docker run --rm --network none --entrypoint age-keygen -v "C:\lumini-backup:/dados" lumini-backup -y /dados/lumini-backup-chave-privada.txt | Set-Content -Encoding ascii C:\lumini-backup\chave-publica.txt
   scp -i C:\caminho\da\chave-ssh C:\lumini-backup\rclone.conf C:\lumini-backup\chave-publica.txt usuario@servidor:
   ```

**Na VM:**

8. Instale o `rclone.conf` (o dono 70 é o usuário do container) e grave a chave pública no `deploy/.env`:
   ```bash
   sudo install -d -o 70 -g 70 deploy/backup-config
   sudo install -o 70 -g 70 -m 600 ~/rclone.conf deploy/backup-config/rclone.conf
   printf '\nBACKUP_AGE_PUBLIC_KEY=%s\n' "$(tr -d '\r\n' < ~/chave-publica.txt)" >> deploy/.env
   rm ~/rclone.conf ~/chave-publica.txt
   ```
9. Preencha no `deploy/.env` as outras variáveis `BACKUP_*` do `deploy/.env.example`. O destino é
   `BACKUP_REMOTE=r2:nome-do-bucket`. Para conferir sem mostrar os valores inteiros:
   ```bash
   grep '^BACKUP_' deploy/.env | cut -c1-36
   ```
10. Ligue só o serviço de backup (os outros não são tocados), faça a primeira cópia e confira:
    ```bash
    docker compose -f deploy/docker-compose.prod.yml --env-file deploy/.env up -d --build --no-deps backup
    docker compose -f deploy/docker-compose.prod.yml --env-file deploy/.env exec backup lumini-backup agora
    ```
    A última linha deve ser `Sinal de sucesso enviado`. Confira também o arquivo no R2 e o sinal no serviço de
    aviso, e depois **teste a restauração** (abaixo).

**Produção:** use a conta da Cloudflare da empresa, com bucket, token e par de chaves **novos**, nunca os de
teste.

### No dia a dia

```bash
docker compose -f deploy/docker-compose.prod.yml --env-file deploy/.env exec backup lumini-backup agora    # copiar na hora
docker compose -f deploy/docker-compose.prod.yml --env-file deploy/.env exec backup lumini-backup listar   # ver as cópias
docker compose -f deploy/docker-compose.prod.yml --env-file deploy/.env logs --tail 50 backup              # ver o que aconteceu
```

### Testar a restauração (no PC)

A chave privada não vai para a VM. Baixe as cópias do R2 para `C:\lumini-backup`, onde está a chave (troque
`BUCKET`), e teste, no PowerShell (compile a imagem antes, como no passo 1, se ela não existir):

```powershell
docker run --rm --entrypoint rclone -v "C:\lumini-backup:/config" lumini-backup copy r2:BUCKET /config --include "lumini_*.dump.age"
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
   antes uma cópia dele:
   ```bash
   docker compose -f deploy/docker-compose.prod.yml --env-file deploy/.env exec backup lumini-backup agora
   ```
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

Sem domínio, o acesso é por IP em HTTP (`SITE_ADDRESS=:80`, `COOKIE_SECURE` vazio e `APP_ENV=staging`).
Com um domínio, o Caddy emite o certificado sozinho e redireciona o HTTP para o HTTPS.

Quem decide o atributo `Secure` dos cookies de login é o `COOKIE_SECURE`, e não é preciso mudar o
`APP_ENV`: ele continua `staging` no servidor de testes (é o que identifica o ambiente como **Teste**) e
`production` em produção. Com o `COOKIE_SECURE` vazio, os cookies só são `Secure` com `APP_ENV=production`.

### Ligar o HTTPS

1. Aponte o domínio para o IP público da VM (registro A) e confira se já resolve: `nslookup seu-dominio`.
2. Deixe as portas 80 e 443 liberadas na rede da nuvem e no firewall da VM. A 80 é necessária mesmo com
   HTTPS.
3. No `deploy/.env`:
   ```
   SITE_ADDRESS=seu-dominio
   CORS_ALLOWED_ORIGINS=https://seu-dominio
   COOKIE_SECURE=true
   ```
4. Aplique:
   ```bash
   docker compose -f deploy/docker-compose.prod.yml --env-file deploy/.env up -d --build
   ```
5. Entre pelo `https://seu-dominio` (o login é pedido de novo) e, na tela **E-mail do sistema**, troque o
   **Endereço do sistema** para `https://seu-dominio`: é ele que vai nos links dos e-mails.
6. Confira:
   ```bash
   curl -I https://seu-dominio/    # 200, sem erro de certificado
   curl -I http://seu-dominio/     # 308, com Location em https
   docker compose -f deploy/docker-compose.prod.yml --env-file deploy/.env logs --tail 50 web    # "certificate obtained successfully"
   ```

A partir daí, o acesso pelo IP deixa de abrir o sistema: use o domínio. Não ligue `COOKIE_SECURE=true` (nem
deixe `APP_ENV=production` com o `COOKIE_SECURE` vazio) num acesso por HTTP: o navegador descarta os cookies
e o login não funciona.

### Se o certificado não sair

Veja o motivo no log do `web` (comando acima). As causas comuns são o domínio ainda não apontar para a VM, a
porta 80 ou 443 fechada e o nome errado no `SITE_ADDRESS`. Corrija e reinicie só o `web`
(`docker compose ... restart web`). Evite ficar reiniciando sem corrigir: o emissor do certificado limita as
tentativas. O certificado fica no volume `caddy_data`; não o apague.

### Voltar ao HTTP

No `deploy/.env`, volte `SITE_ADDRESS=:80`, `CORS_ALLOWED_ORIGINS` para o endereço `http://` usado e
`COOKIE_SECURE=false`, rode o mesmo `up -d --build` e acerte o **Endereço do sistema**. Acesse pelo IP: o
navegador que já abriu o domínio pode continuar indo para o HTTPS nele.

## Cache do navegador

O `deploy/Caddyfile` manda o navegador guardar os arquivos de `/assets/` por um ano (o nome deles muda
a cada versão) e conferir o `index.html` e os demais arquivos de nome fixo antes de usar, então uma versão
nova aparece sem limpar o cache. Um arquivo que não existe em `/assets/` responde 404. Em `/api` e
`/swagger` o Caddy não mexe no cache.

Para conferir (troque o endereço pelo do sistema e o nome do arquivo por um que o `index.html` cite):

```bash
curl -I http://SEU_ENDERECO/                        # Cache-Control: no-cache
curl -I http://SEU_ENDERECO/assets/NOME_DO_ARQUIVO  # Cache-Control: public, max-age=31536000, immutable
```

## Notas de infraestrutura (OCI)

- VM `VM.Standard.A1.Flex` (Ampere, arm64): as imagens são compiladas na própria VM.
- Portas 80 e 443 liberadas na Security List da VCN e no iptables do Ubuntu.
- A chave SSH da VM fica fora do repositório.
