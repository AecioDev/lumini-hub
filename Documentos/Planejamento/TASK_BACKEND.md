# Tarefa de deploy: cache dos arquivos no navegador e HTTPS na VM

- **Sprint:** 2
- **Situação:** Concluída
- **ID:** CFG-075 (Parte 1, aprovada) e CFG-043 (Parte 2)
- **Escrita em:** 29/12/2026
- **Área:** `deploy/`, `.dockerignore`, `Backend/common/config` e `api.auth` (só os cookies)
- **Depende de:** CFG-074 (telas carregadas só quando abertas). Sem mudança de banco, de backend nem de tela.

## Objetivo

O navegador guarda os arquivos das telas e não os baixa de novo, e sempre confere se há uma versão nova do sistema.

## Situação atual

- O Caddy entrega o frontend sem `Cache-Control`: cada navegador decide sozinho o que guardar.
- Os arquivos em `/assets/` têm hash no nome, que muda a cada versão. O `index.html` e o `favicon.svg` têm nome fixo.
- Um arquivo que não existe em `/assets/` recebe o `index.html` com status 200, por causa do `try_files`. Com cache longo, essa resposta errada ficaria guardada.

## Decisões fechadas

1. **`/assets/*` existente:** `Cache-Control: public, max-age=31536000, immutable`.
2. **`/assets/*` inexistente:** 404 de verdade, sem cache longo e sem devolver o `index.html`. A recarga automática do CFG-074 continua funcionando com o 404.
3. **`index.html`, em qualquer endereço de tela** (`/`, `/customers`, `/settings/users/3/edit`): `Cache-Control: no-cache`, que guarda mas confere antes de usar.
4. **Outros arquivos de nome fixo** (`favicon.svg`): também `no-cache`.
5. `/api/*` e `/swagger/*` não mudam: o Caddy não acrescenta nem altera cache neles.
6. O `encode gzip` e o `SITE_ADDRESS` continuam como estão.
7. `deploy/README.md`: uma nota curta sobre o cache e como conferi-lo com `curl -I`.

## Fica de fora

Mudar compressão, HTTPS (CFG-043), service worker e cache das respostas da API.

## Critérios de aceite

1. `caddy validate` aceita o arquivo, sem avisos novos.
2. Decisões 1 a 5 conferidas com `curl` na imagem de verdade (`Dockerfile.frontend`), inclusive uma tela aberta direto pelo endereço.
3. Segunda visita ao `index.html` sem versão nova: 304. Depois de trocar o `index.html`: 200 com o conteúdo novo.

## Divisão dos testes (para não repetir)

- **Executor:** critérios 1 a 3, em container.
- **PO:** leitura do arquivo e dos resultados, sem Revisor, por ser pequena.
- **Usuário:** na VM, depois de atualizá-la.

# Parte 2: HTTPS na VM de teste (CFG-043)

O CFG-075, acima, está aprovado e só espera o teste na VM. As duas partes vão para a VM na mesma atualização.

## Objetivo

O sistema abre em HTTPS por um domínio, com os cookies de login protegidos, e a VM de teste continua identificada como **Teste**.

## Situação atual

- O Caddy já emite o certificado sozinho quando `SITE_ADDRESS` é um domínio, e o compose já publica 80 e 443 e guarda o `/data`.
- Os cookies só ganham `Secure` com `APP_ENV=production` (seis pontos em `api.auth/internal/handlers/auth.go`). Esse valor também aparece na barra de status, então a VM de teste se apresentaria como produção.
- No `deploy/.env.example`, as variáveis vazias têm comentário na mesma linha (`JWT_SECRET=   # openssl...`): sem preencher, o valor vira o próprio comentário e passa pela exigência do compose.
- `deploy/.env` e `deploy/backup-config/` vão no contexto enviado ao Docker.

## Decisões fechadas

1. **Variável nova `COOKIE_SECURE`** (`true`/`false`), lida no `common/config`. Ausente ou vazia: vale o de hoje (`true` só com `APP_ENV=production`). Valor inválido: o serviço não sobe, com mensagem clara, como as outras booleanas. Os seis pontos do `auth.go` passam a usar esse valor único.
2. `docker-compose.prod.yml` repassa `COOKIE_SECURE` aos serviços, sem obrigar a preencher. `Backend/.env.example` e `deploy/.env.example` a explicam em uma ou duas linhas.
3. `deploy/.env.example`: nenhuma variável com comentário na mesma linha; os comentários vão para a linha de cima.
4. `.dockerignore`: excluir `.env` e `.env.*` de qualquer pasta (mantendo os `.env.example`) e `deploy/backup-config`.
5. `deploy/README.md`, seção "HTTP, domínio e HTTPS": passo a passo para ligar (domínio apontando para a VM, `SITE_ADDRESS`, `CORS_ALLOWED_ORIGINS` com `https://`, `COOKIE_SECURE=true`; `APP_ENV` fica `staging` no teste e `production` em produção), acertar o **Endereço do sistema** na tela E-mail do sistema, conferir (`curl -I` e log do `web`), o que fazer se o certificado não sair, e como voltar ao HTTP. Avisar que o acesso pelo IP deixa de abrir o sistema e que `COOKIE_SECURE=true` em HTTP impede o login. Corrigir o que o README e os comentários dizem hoje sobre `APP_ENV=production` ser necessário.
6. O domínio real, o IP e o nome do servidor **não** entram em nenhum arquivo do repositório: usar `seu-dominio`.

## Fica de fora

HSTS, HTTP/3, redirecionar o IP para o domínio, domínio próprio e domínio por cliente (MT-001), alterações no banco e nas telas.

## Critérios de aceite

1. Testes automáticos: `COOKIE_SECURE` ausente, vazia, `true`, `false` e inválida, com `APP_ENV` `staging` e `production`; e um teste do `auth.go` que confere o `Secure` no `Set-Cookie`.
2. `docker compose config` válido, com e sem `COOKIE_SECURE`; com o `.env.example` sem preencher, o compose recusa subir por falta das variáveis obrigatórias.
3. Em container, com `SITE_ADDRESS=localhost` (certificado interno do Caddy): HTTPS responde, HTTP redireciona para HTTPS, e os cabeçalhos de cache do CFG-075 continuam iguais em HTTPS.
4. As imagens de backend e frontend continuam construindo com o novo `.dockerignore`.

## Divisão dos testes

- **Executor:** critérios 1 a 4.
- **PO:** leitura do código e dos resultados, sem Revisor, por ser pequena.
- **Usuário:** na VM, junto com o CFG-075.

## Andamento

### Resumo Executor: rodada 1 (29/12/2026)
- **Feito:** `/assets/*` existente com cache de um ano; inexistente responde 404; `index.html` (qualquer tela) e `favicon.svg` com `no-cache`; `/api` e `/swagger` intocados; nota no `deploy/README.md`.
- **Arquivos alterados:** `deploy/Caddyfile`, `deploy/README.md`, `PROXIMA_VERSAO.md`, `BACKLOG.md`.
- **Validação (imagem do `Dockerfile.frontend`, em container):** `caddy validate` válido, com o mesmo único aviso do arquivo original (só porta HTTP). `curl`: critério 2 conferido (assets 200 com `immutable`; inexistente 404 sem `Cache-Control`; `/`, `/index.html`, `/customers`, `/settings/users/3/edit` e `favicon.svg` com `no-cache`; `Cache-Control` do gateway simulado preservado e nada acrescentado quando ele não manda; `gzip` ativo). Critério 3: 304 na revisita e 200 com o conteúdo novo após trocar o `index.html`. Containers, rede e imagem de teste removidos.
- **Não verificado / avisos:** VM, HTTPS com domínio, navegador e a recarga do CFG-074 com o 404 (só o status foi conferido). O `index.html` é pequeno demais para o `gzip` (como antes).

### Resumo PO: rodada 1 (29/12/2026): LIBERADA PARA TESTE NA VM
- Configuração lida pelo PO, sem Revisor, por ser pequena. Os critérios 1 a 3 foram conferidos pelo Executor em container; falta a VM.
- Para o CFG-043: incluir `deploy/.env` e `deploy/backup-config/` no `.dockerignore`. Hoje eles vão no contexto enviado ao Docker, mas não entram em nenhuma imagem.

### Resumo Executor: rodada 2 (29/12/2026)
- **Feito (CFG-043):** variável `COOKIE_SECURE` no `common/config` (vazia ou ausente: `true` só com `APP_ENV=production`; inválida: o serviço não sobe), usada nos seis pontos do `auth.go`; repassada no compose; `.env.example` sem comentário na mesma linha; `.dockerignore` exclui `.env`, `.env.*` (menos os `.env.example`) e `deploy/backup-config`; passo a passo de HTTPS no `deploy/README.md`. Parte 1 preservada.
- **Arquivos alterados:** `Backend/common/config/config.go` e `config_cookie_test.go` (novo); `api.auth/internal/handlers/auth.go` e `auth_cookie_test.go` (novo); `Backend/.env.example`; `deploy/docker-compose.prod.yml`, `.env.example`, `README.md`; `.dockerignore`; `PROXIMA_VERSAO.md`, `BACKLOG.md`.
- **Validação** (em cópia do repositório sem os `.env`): critério 1: `go build work` e os testes de `common/config` e `api.auth/internal/handlers` passam. Critério 2: `compose config` válido com e sem a variável; com o `.env.example` sem preencher, recusa por falta das obrigatórias. Critério 3 (`SITE_ADDRESS=localhost`): certificado interno emitido, HTTP responde 308 para HTTPS, cabeçalhos de cache iguais aos do CFG-075 em HTTPS, 404 no asset inexistente e 304 na revisita. Critério 4: imagem do frontend e as quatro do backend constroem. `caddy validate` válido.
- **Não verificado / avisos:** o teste do `Set-Cookie` cobre o logout (dois dos seis pontos); login e renovação precisam de banco e foram conferidos só no código. A exclusão dos arquivos pelo `.dockerignore` não foi testada na prática (o modo automático bloqueou o teste com arquivos fictícios). Domínio real, certificado público, navegador e VM não testados. Pelo IP em HTTP, o Caddy responde 308 para `https://IP`, que falha.

### Resumo PO: rodada 2 (29/12/2026): LIBERADA PARA TESTE NA VM
- Alterações lidas pelo PO, sem Revisor, por serem pequenas; testes do `common` e do `api.auth` rodados de novo, sem banco, e aprovados.
- Conferidos só na leitura: o `Secure` nos cookies do login e da renovação (o teste automático cobre a saída) e a exclusão dos `.env` pelo `.dockerignore`. O cookie do login é conferido pelo usuário na VM.
- Falta: domínio real, certificado público e navegador, na VM.

### Teste do usuário (29/12/2026, na VM): APROVADA
- Usuário: login em HTTPS no computador e no celular, cadastro de usuário e criação de senha pelo link do e-mail.
- PO, de fora: certificado válido, HTTP redireciona (308), telas com `no-cache` e 304 na revisita, `/assets/` com `immutable` e gzip, asset inexistente 404, API no ar.
- Na atualização, os serviços recusaram subir porque a VM estava com `DB_AUTO_MIGRATE=false` e a migração `0006` pendente. Ligado, a migração entrou. Aviso registrado no `PROXIMA_VERSAO.md`.
