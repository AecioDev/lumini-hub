# Tarefa de deploy: backup diário do banco da VM

- **Sprint:** 2
- **Situação:** Aguardando teste do usuário (rodada 1)
- **ID:** CFG-071
- **Escrita em:** 27/12/2026
- **Área:** `deploy/`. Exceção desta tarefa: ela usa este arquivo e o Executor e o Revisor de backend, mas altera **só** `deploy/` (e o `.gitignore`, se preciso). Nada em `Backend/` nem em `Frontend/`.
- **Depende de:** nada para implementar. Para ligar na VM, o usuário precisa da conta de armazenamento, da chave e do aviso (seção "Parte do usuário").

## Objetivo

O banco da VM ganha uma cópia automática por dia, criptografada e guardada fora dela, com aviso quando falhar e um jeito testado de restaurar.

## Situação atual

- O banco vive só no volume `postgres_data` (`deploy/docker-compose.prod.yml`, Postgres 15). Se a VM se perder, perde-se tudo.
- Não há outro dado a copiar do sistema: os serviços não têm volume próprio. O `deploy/.env` fica fora do backup, porque tem segredos.
- A VM é arm64 e as imagens são compiladas nela.

## Decisões fechadas

1. **Frequência e guarda:** uma cópia por dia, às 3h de Brasília por padrão (horário configurável), mantendo as **7 mais recentes** na VM e no destino externo. Contar cópias, não dias: se o backup falhar por uma semana, as antigas não podem ser apagadas.
2. **Onde roda:** um serviço `backup` no `docker-compose.prod.yml`, com imagem própria e `pg_dump` da mesma versão principal do Postgres. Nada instalado direto na VM. Só fala com o Postgres pela rede interna e não expõe porta.
3. **Criptografia por par de chaves** (sugestão: `age`): a VM guarda só a chave **pública**; a privada fica com o usuário e nunca vai para a VM no dia a dia, para o Dropbox nem para o git. Assim, quem invadir a VM ou o Dropbox não lê as cópias.
4. **Destino externo configurável** (sugestão: `rclone`), começando pelo Dropbox, sem amarrar o script a ele. A credencial fica num arquivo da VM, fora do git. Pedir o menor acesso possível: se der, só a uma pasta do aplicativo.
5. **Aviso de falha por serviço externo que espera um sinal** (sugestão: Healthchecks.io): o script chama um endereço ao terminar bem e outro ao falhar. Se o sinal não chegar, inclusive com a VM desligada, o serviço manda e-mail ao usuário. O endereço é um segredo, vai em variável de ambiente, e a chamada **não leva dado nenhum** do sistema (nem log, nem nome do banco).
6. **O sinal de sucesso só sai** depois de: cópia gerada, conferida (`pg_restore --list` ou equivalente), criptografada, enviada e confirmada no destino.
7. **Ordem segura:** só apagar cópias antigas depois de a nova estar confirmada. A limpeza mexe apenas em arquivos com o nome padrão do backup, nunca em outros da mesma pasta.
8. **Cópia sem criptografia** nunca vai para fora nem fica no disco: o arquivo intermediário, se existir, é apagado também quando houver erro.
9. **Sem configuração, o resto do sistema sobe normalmente.** O serviço `backup` avisa com clareza no log o que falta e não faz cópia nem dá sinal de sucesso.
10. **Restauração nunca por cima do banco em uso.** O comando de teste restaura num Postgres descartável e mostra a versão do banco (`schema_versions`) e a contagem das principais tabelas. A restauração de verdade fica como passo a passo no README, com os avisos.

## O que entra

- Serviço, imagem e scripts em `deploy/`, com um comando para rodar o backup na hora (servirá também antes de cada atualização).
- Variáveis novas no `deploy/.env.example`, sem valores, com explicação curta.
- Seção "Backup e restauração" no `deploy/README.md`:
  - ligar pela primeira vez: gerar o par de chaves no PC, autorizar o Dropbox, criar o aviso e conferir a primeira cópia;
  - rodar na hora e ver a última cópia;
  - testar a restauração **no PC do usuário** (Windows, PowerShell, com Docker), para a chave privada não ir para a VM;
  - restaurar de verdade, numa VM nova ou na mesma;
  - **o que guardar em local separado:** a chave privada do backup e a `CERTIFICATE_ENCRYPTION_KEY`. Sem a primeira, nenhuma cópia abre; sem a segunda, os certificados e as senhas de SMTP restaurados não abrem. Nunca na mesma conta das cópias.
- Linha no `PROXIMA_VERSAO.md`, na parte de configuração do servidor, e a nota no `BACKLOG.md`.

## Fica de fora

- Backup por cliente, download pelo cliente e intervalo menor: sistema de gestão (MT-001).
- Tela ou rota no Lumini Hub, e qualquer mudança de banco.
- Alertas de saúde do sistema (CFG-079) e HTTPS (CFG-043).
- Publicar na VM: é do papel Release, com o OK do usuário.

## Segurança

- **Nunca** usar o banco de desenvolvimento, a conta de armazenamento nem as chaves do usuário. Testar com Postgres descartável, dados fictícios, chaves geradas para o teste e um destino local em pasta temporária.
- Senha do banco e credenciais não aparecem em log, em argumento de linha de comando visível em `ps` nem no arquivo da tarefa.
- Scripts com fim de linha LF, inclusive no checkout do Windows (conferir `.gitattributes`): com CRLF eles quebram no container.
- Nenhum IP, endereço de servidor, credencial ou chave no repositório.

## Critérios de aceite

1. Com tudo configurado, uma execução gera uma cópia criptografada na VM e no destino, e dá o sinal de sucesso.
2. A cópia não abre sem a chave privada; com ela, restaura num Postgres vazio com as mesmas contagens da origem.
3. Falha em cada etapa (banco fora, cópia inválida, sem chave pública, envio recusado) termina com erro claro no log, sinal de falha, nenhuma cópia antiga apagada e nenhum arquivo sem criptografia no disco.
4. Com 9 cópias, sobram as 7 mais recentes, na VM e no destino, e um arquivo alheio na mesma pasta continua lá.
5. O agendamento dispara no horário configurado, no fuso certo.
6. Sem as variáveis, `docker compose ... config` é válido, os outros serviços sobem, e o `backup` diz o que falta.
7. Aviso externo fora do ar não faz o backup falhar; fica registrado no log.

## Verificação

- Testar os critérios 1 a 7 em containers descartáveis, com nome de projeto próprio, sem tocar em containers, volumes ou serviços do usuário, e removê-los no fim.
- `docker compose -f deploy/docker-compose.prod.yml --env-file <arquivo de teste> config`.
- Dizer no resumo se a imagem foi compilada para arm64 ou se isso ficou para a VM.
- Se não houver Docker na máquina, parar e avisar, em vez de entregar sem testar.
- `Backend/` não muda, então `go build` e `go test` não são necessários.

## Parte do usuário (depois da aprovação do Revisor)

1. Criar a conta no Dropbox ou similar e a do serviço de aviso.
2. Gerar o par de chaves no PC e guardar a privada em local seguro.
3. Publicar com o papel Release, preencher as variáveis na VM e testar uma restauração.

## Andamento

### Resumo Executor: rodada 1 (27/12/2026)
- **Feito:** serviço `backup` (imagem própria sobre `postgres:15-alpine`, com `age`, `rclone` e `curl`), comandos `agora`, `listar`, `gerar-chave`, `testar-restauracao` e `abrir`, variáveis no `.env.example` e a seção "Backup e restauração" no README. A cópia vai por pipe do `pg_dump` ao `age`, então nunca há arquivo sem criptografia na VM; a conferência lê a cópia inteira, não só o índice.
- **Arquivos alterados:** `deploy/backup/` (novo: `Dockerfile`, `lumini-backup.sh`, `lumini-restauracao.sh`), `deploy/docker-compose.prod.yml`, `deploy/.env.example`, `deploy/README.md`, `.gitignore`, `.gitattributes` (novo), `PROXIMA_VERSAO.md` e a nota no `BACKLOG.md`.
- **Validação:** `docker compose config` válido e imagem compilada; execução completa com cópia na VM e no destino e sinal de sucesso; restauração pelo PowerShell com as mesmas contagens da origem. Antes de o escopo dos testes ser reduzido, também passaram: chave errada não abre; banco fora, senha errada, cópia truncada ou inválida, configuração faltando, destino fora do ar, envio não confirmado, listagem ou exclusão recusada e disco cheio; 7 mais recentes com arquivos alheios preservados; disparo no horário de Brasília; sistema completo no ar sem as variáveis; aviso fora do ar; execução simultânea e interrompida; troca de banco do README; imagem arm64 compilada e com as ferramentas abrindo sob emulação.
- **Para o Revisor:** conferência independente dos critérios 1 a 7. Não testados: Dropbox e Healthchecks.io reais, um backup completo em arm64, a permissão do `rclone.conf` num Linux real (pasta com dono 70) e o checkout do Windows com LF (só o atributo do git foi conferido; o teste com clone foi inconclusivo).
- **Avisos:** (1) falha só na limpeza das antigas também dá sinal de falha, com a cópia nova já salva. (2) Cópia que não chega ao destino fica na VM, e elas se acumulam até o próximo sucesso. (3) Problema anterior, não alterado: no `.env.example`, `DB_PASSWORD=   # comentário` (e `JWT_SECRET`, `CERTIFICATE_ENCRYPTION_KEY`, `BOOTSTRAP_ADMIN_PASSWORD`) vira o próprio comentário como valor se a linha não for preenchida, em vez de dar erro.

### Resumo Revisor: rodada 1 (27/12/2026): APROVADO
- **Conferido:** leitura dos scripts, do `Dockerfile`, do compose, do `.env.example`, do README, do `.gitignore` e do `.gitattributes`: erros do pipe `pg_dump`/`age` são tratados um a um; nada é apagado antes de o destino confirmar; a limpeza só pega o nome padrão; o endereço de aviso não vai para log nem argumento; a restauração de teste não alcança o banco em uso. Alterações dentro do escopo.
- **Testado em containers descartáveis (amd64):** cópia completa e restauração pela chave privada, com as mesmas contagens; envio recusado (sinal de falha, nenhuma antiga apagada, nada sem criptografia no disco); limpeza de 9 ou mais para 7 na VM e no destino, com arquivos alheios preservados; `rclone.conf` com dono 70 e modo 600 regravado pelo rclone na renovação do token (servidor local); comandos de restauração do README (passos 3, 4 e 7).
- **Não verificado:** Dropbox e Healthchecks.io reais; VM arm64 (permissões conferidas só em volume Linux do Docker); criação do app no Dropbox e telas do `rclone config`; `scp`.
- **Observações (não bloqueiam):** no README, depois do `winget install` é preciso abrir um PowerShell novo; o passo 5 poderia mostrar o comando `scp` do `rclone.conf`; e o passo 2 da restauração cita `lumini-backup agora` sem o comando completo (está em "No dia a dia").

### Resumo PO: rodada 1 (27/12/2026): LIBERADA PARA TESTE
- **Conferido:** resumos, script de backup, compose e README. Não repeti os testes. O teste depende de o código estar na `develop` e na VM; sobe só o serviço `backup`, sem reiniciar os outros.
- **Roteiro**, com os comandos em "Backup e restauração" no `deploy/README.md`:
  1. Ligar pela primeira vez (passos 1 a 7). Depois do `winget install`, abrir um PowerShell novo.
  2. Cópia na hora: termina com "Sinal de sucesso enviado"; o arquivo aparece no Dropbox e o sinal, no serviço de aviso.
  3. `listar`: a mesma cópia na VM e no destino.
  4. Restauração no PC: versão do banco e contagens batem com o sistema.
  5. Falha: parar o serviço `backup` e, passado o horário e a tolerância, receber o e-mail. Ligar de novo.
  6. No dia seguinte: cópia das 3h feita sozinha.
  7. O sistema continua funcionando normalmente.
