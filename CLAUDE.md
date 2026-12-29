# CLAUDE.md

Este arquivo orienta o Claude Code (claude.ai/code) ao trabalhar com o código deste repositório.

## Visão geral do projeto

O Lumini Hub é um sistema ERP com backend em microsserviços Go (`Backend/`) e frontend em Vite + React + Ant Design (`Frontend/`). É um **sistema novo, feito do zero**, e não uma migração nem uma reescrita de um sistema existente. Está organizado em módulos de ERP (CRM, Estoque/Produtos, Compras, Vendas/Caixas, Financeiro, Fiscal, Contabilidade), acompanhados em `Documentos/Planejamento/`. O módulo de Integrações (`api.integrations`, hoje pausado) conecta o sistema a serviços externos, como a Loja Integrada. O acesso a qualquer banco legado de cliente é feito por uma aplicação separada, fora deste sistema.

## Comandos

### Backend (Go, a partir de `Backend/`)
```powershell
.\run_services.bat        # compila em Backend/bin/ e sobe api.gateway (4000), api.auth (4001), api.core (4002), api.integrations (4007) em janelas separadas
go build work              # compila todos os módulos do go.work (./... falha aqui: a raiz de Backend/ não é um módulo)
go test work                # roda os testes; os que precisam de Postgres são ignorados se TEST_DATABASE_URL não estiver definida (ver `.claude/rules/banco.md`)
```
Exige um PostgreSQL local na porta 5432 e um `Backend/.env` (ver `Backend/.env.example`; ele também documenta `DB_AUTO_MIGRATE`, `BOOTSTRAP_ADMIN_*` e `TEST_DATABASE_URL`).

O `run_services.bat` compila os quatro serviços sempre nos mesmos arquivos (`Backend/bin/api.*.exe`, fora do git) e só abre as janelas se todos compilarem; com um serviço ainda aberto, ele avisa e para, sem encerrar nada. `run_services.bat compilar` só compila. A compilação é pelo arquivo (`go build main.go`, como no `go run main.go`, que continua valendo para uso avulso), ou seja, **apenas o `main.go`**: tudo o que o `main.go` usa precisa estar nele ou em um pacote importado, nunca em outro arquivo do `package main` (passa em `go build .`, mas quebra essa compilação com `undefined`). O `api.auth` tem um teste (`TestMainCompilaSozinho`) que protege isso.

Regerar o Swagger depois de adicionar ou alterar handlers (rodar a partir de `Backend/microservices/api.gateway/`):
```powershell
swag init -g main.go -d ./,../../common,../api.auth,../api.core --parseDependency
```

### Frontend (Vite + React, a partir de `Frontend/`)
```powershell
pnpm install
pnpm dev      # servidor Vite em http://localhost:3000 (porta fixada no vite.config.ts para bater com o CORS do gateway)
pnpm build    # tsc -b && vite build
pnpm lint     # eslint .
```
Não há executor de testes configurado no frontend. Exige um `Frontend/.env.local` com `VITE_API_URL` (padrão `http://localhost:4000/api`, ou seja, o gateway).

Login local: o usuário é `admin` e a senha é a que estava em `BOOTSTRAP_ADMIN_PASSWORD` no primeiro boot do banco (8 a 72 caracteres; remova a variável do `.env` depois). Um banco novo e vazio não tem usuários até que `BOOTSTRAP_ADMIN_*` seja definido (ver `.claude/rules/banco.md`). Depois de entrar, a senha pode ser trocada pela tela de Usuários (a API aceita a partir de 6 caracteres).

## Arquitetura do backend

Go Workspace (`Backend/go.work`) com cinco módulos:
- **`common/`**: pacote compartilhado: `config` (leitura do ambiente), `database` (pool GORM/Postgres), `middlewares` (`AuthMiddleware` com JWT no cookie, `RequirePermission` para RBAC), `utils` (JWT, bcrypt, `response.go`, paginação), `repository` (`Repository[T]` / `GormRepository[T]` genéricos), `pkcs12` (leitura do certificado A1 em DER e BER; cópia adaptada de uma biblioteca, com licença própria).
- **`microservices/api.gateway`** (porta 4000): única porta de entrada. Faz proxy reverso por prefixo de caminho para os outros serviços e é o **único** lugar onde o CORS é configurado.
- **`microservices/api.auth`** (porta 4001): usuários, perfis, permissões, itens de menu (árvore dinâmica da barra lateral), login/refresh (cookies HTTP-only).
- **`microservices/api.core`** (porta 4002): clientes, fornecedores, endereços, contatos, documentos, empresas (multiempresa).
- **`microservices/api.integrations`** (porta 4007): integrações do sistema com serviços externos (hoje, a Loja Integrada), ver [integracoes.md](.claude/rules/integracoes.md).

```mermaid
graph TD
    Client[Frontend - Vite/React/antd<br>Porta 3000] -->|HTTP/API| Gateway[api.gateway<br>Porta 4000]
    Gateway -->|/api/auth, /api/users, /api/roles, /api/permissions, /api/menu-items| Auth[api.auth<br>Porta 4001]
    Gateway -->|/api/customers, /api/suppliers, /api/companies| Core[api.core<br>Porta 4002]
    Gateway -->|/api/integrations| Integrations[api.integrations<br>Porta 4007]
    Auth -.->|imports| Common[common]
    Core -.->|imports| Common
    Integrations -.->|imports| Common
    Auth --> PG[(PostgreSQL<br>Porta 5432)]
    Core --> PG
    Integrations --> PG
    Integrations <-->|webhook + REST| LI[Loja Integrada]
```

`api.auth`, `api.core` e `api.integrations` dividem, por enquanto, um único banco Postgres físico, mas nunca fazem join entre as tabelas uns dos outros. Dados entre serviços (por exemplo, o `User` dentro de um DTO de Customer) trafegam como IDs simples e são reidratados numa struct local simplificada (por exemplo, `ApiUser`), nunca como uma relação GORM.

## Regras por área (`.claude/rules/`)

O detalhe de cada área fica em arquivos próprios, que o Claude Code carrega sozinho ao ler ou editar um arquivo daquela área. **Leia o arquivo com a ferramenta Read antes** quando ele ainda não estiver carregado e você for planejar, responder ou revisar algo da área, ou alterar arquivos pelo terminal. São regras obrigatórias, com o mesmo peso deste arquivo.

| Arquivo | Conteúdo |
|---|---|
| `backend.md` | Padrões obrigatórios do backend (respostas, repository, Unit of Work, busca, SQL Injection, tamanho dos campos, CORS, rotas) e como adicionar uma entidade nova |
| `rbac-sessao.md` | Perfis e permissões, diferença entre DEVELOP e ADMIN, sessão e login |
| `banco.md` | Schema do banco, `DB_AUTO_MIGRATE`, versão do banco, migrações SQL, seed, testes com Postgres e parâmetros gerais do sistema |
| `email.md` | Envio de e-mail, templates, recuperação de senha e convite de usuário |
| `auditoria.md` | O que é gravado em `system_logs` e como é consultado |
| `notificacoes.md` | Notificações do sistema (sininho): quem cria, rotas e o que a mensagem não pode levar |
| `menu.md` | Menu lateral vindo do banco e favoritos |
| `frontend.md` | Arquitetura do frontend, layout e responsividade, listas e filtros, padrão de CRUD, coluna ID |
| `integracoes.md` | `api.integrations` (pausado) |

Essenciais, valem sempre: toda escrita no banco passa por `s.uow.Execute(...)`; SQL só com parâmetros (`?`); CORS só no `api.gateway`; criar e editar são páginas inteiras, nunca modais; toda rotina nova avalia se precisa de notificação (sininho) e, se precisar, já sai com ela (ver `notificacoes.md`); pergunte ao usuário antes de criar uma tabela 1:1. Ao mudar uma regra, edite o arquivo da área, não este.

## Convenções de nomes e campos

### Campos com máscara (CPF/CNPJ/telefone/CEP): máscara na tela, sem pontuação no banco

Decidido em 2026-09-05, vale para todo campo desse tipo, passado e futuro (`Company.cnpj`, qualquer campo futuro de telefone/CEP etc.): o frontend mostra e recebe a digitação com a máscara (melhor UX, e o próprio formato da máscara já é uma validação de formato gratuita no cliente: por exemplo, recusar um CNPJ com a quantidade errada de dígitos enquanto se digita), mas **somente os dígitos puros são enviados ao backend e gravados no banco**: nunca persista a pontuação. **Exceção do CNPJ** (2026-12-23): o formato novo da Receita tem letras, então o CNPJ é gravado sem pontuação e com as letras em maiúsculas, quando houver (clientes, fornecedores e empresas aceitam letras, na tela e no backend); CPF, telefone e CEP continuam só com dígitos. No backend, use `utils.NormalizeDocument`, `utils.IsValidCPF` e `utils.IsValidCNPJ`. No frontend, use o `MaskedInput` (`components/common/MaskedInput.tsx`: mostra a máscara e devolve o valor puro) com as funções de `utils/masks.ts`, e `utils/document.ts` para validar CPF e CNPJ; não há biblioteca de máscara, e nunca se grava a string mascarada. Isso diz respeito só ao frontend: os campos de request/DTO do backend para esses valores são sempre strings simples, já sem máscara, sem validação de formato no backend além de tamanho, caracteres aceitos e dígito verificador, se for o caso.

### Campos brasileiros de documento/endereço mantêm o nome brasileiro, não uma tradução literal para o inglês

Decidido em 2026-09-05: a convenção de nomes do projeto é identificadores em inglês, mas alguns tipos de documento legal/postal brasileiros são tão específicos e universalmente chamados pela sua sigla em português (na conversa, na UI, na cabeça de todo desenvolvedor brasileiro) que traduzi-los literalmente atrapalha a clareza em vez de ajudar: `CNPJ`/`CPF`/`CEP`/`RG` não são "TaxID"/"PersonalID"/"PostalCode"/qualquer outra coisa, são vocabulário de domínio. Exemplo: `Company.TaxID` foi renomeado para `Company.CNPJ` (campo Go, chave JSON `cnpj`, coluna do banco `cnpj`, campo TS, chave do schema Zod); a mesma regra vale para CPF/CEP/RG onde aparecerem a seguir (por exemplo, o campo CEP de uma futura entidade Address). Mantenha a própria sigla em português/maiúscula como identificador em todas as camadas (campo de struct Go, tag JSON, coluna do banco, tipo TS): não invente uma tradução em inglês. Isso **não** se estende a substantivos comuns de negócio que apenas são ditos em português na conversa (`empresa` continua virando `Company`, `usuário` continua virando `User`): vale só para essas siglas fixas de documentos legais/postais.

## Fluxo de trabalho / Planejamento

Quem conduz o trabalho é o usuário: toda tarefa começa numa conversa com ele, e nada roda sozinho. Não há subagentes, quadro Kanban nem acompanhamento automático de tarefas neste projeto (removidos em 2026-10-20). Não crie agentes a menos que o usuário peça.

- `Documentos/Planejamento/` guarda o escopo e o histórico de cada módulo (`Modulo_0_Configuracao` ... `Modulo_9_Integracoes`): `plano_*.md` (escopo, banco, regras de negócio, arquivos afetados). Os `tasks_*.md` de trabalhos fechados estão em `Documentos/Planejamento/Arquivo/` (só consulta); o único que continua na pasta do módulo é o `tasks_integrations.md` (Módulo 9, pausado). O `Documentos/Planejamento/README.md` explica a organização.
- Leia esses arquivos só quando o usuário apontar um módulo/funcionalidade, ou quando precisar das regras de negócio da tarefa em mãos. Os arquivos de `Arquivo/` são muito grandes (o `tasks_empresa.md` tem cerca de 330 KB): busque o trecho relevante, nunca leia o arquivo inteiro.
- **Papéis de trabalho**: o usuário escolhe um papel por conversa, pelos comandos `/po` (PO e Scrum Master), `/executor`, `/revisor` (não altera código) e `/release`, ou pedindo em texto (nesse caso, leia o arquivo do papel e assuma-o). As regras de cada papel ficam só em `.agent/roles/` (`po_scrum.md`, `executor.md`, `revisor.md`, `release.md` e o `ciclo.md`, comum a todos), compartilhadas com o Antigravity; os comandos em `.claude/skills/` apenas apontam para lá. Não assuma nem troque de papel por conta própria; sem papel definido, valem só as regras deste arquivo. A tarefa passa de PO para Executor e Revisor por `Documentos/Planejamento/TASK_BACKEND.md` e `TASK_FRONTEND.md` (escopo fechado da tarefa em andamento, escrito pelo PO, um arquivo por área; existe só o da área envolvida). Executor e Revisor trabalham em uma área por conversa (`/executor backend`, `/revisor frontend`) e não alteram a outra. O ciclo entre os papéis (situação da tarefa, resumos do Executor, do Revisor e do PO gravados no próprio arquivo da tarefa) e a sprint (`SPRINT_ATUAL.md`, uma sprint = uma versão) estão em `.agent/roles/ciclo.md`.
- **Claude Code e Antigravity**: o `GEMINI.md` é o resumo deste arquivo e de `.claude/rules/` para o Antigravity (menos de 24.000 bytes) e `.agents/skills/` é a cópia das skills `lumini_hub_*` e `agent-browser` de `.claude/skills/`. O Claude Code não carrega nenhum dos dois: ao mudar uma regra ou uma dessas skills, atualize os dois lados na mesma tarefa.
- **O controle do trabalho fica em dois arquivos pequenos em `Documentos/Planejamento/`**: `BACKLOG.md` (o que foi feito e o que falta, `[ ]`/`[x]`; todo item tem um ID `PREFIXO-NNN`, como `CFG-014`, sendo o prefixo o módulo da tabela no topo desse arquivo e o número sequencial por prefixo e nunca reaproveitado; dê a todo item novo o próximo ID livre e cite-o no `PROXIMA_VERSAO.md`; só recebe `[x]` o que o usuário testou e aprovou: ele mesmo marca, ou o PO, depois que ele disser na conversa que testou) e `PROXIMA_VERSAO.md` (mudanças feitas desde o último envio ao servidor). Quando terminar uma tarefa que o usuário pediu, acrescente uma linha ao `PROXIMA_VERSAO.md` e mostre-a; se a tarefa estiver no `BACKLOG.md`, mantenha-a `[ ]` com a nota `(implementado, aguardando teste)`. Quando o usuário pedir um release, leia o `PROXIMA_VERSAO.md`, atualize as constantes em `Backend/common/dbversion/dbversion.go` (`AppVersion` sempre, `Required` só se o release tiver mudanças de banco), escreva `releases/Release_<versão>.md` no formato de `releases/Release_2026.6.7.0.md` (vai para o portal, lido por quem usa o sistema: simples e direto, só com título `# Lumini Hub — Release <versão>`, versão do sistema, tema, data de geração e as seções `1. Novidades` e `2. Correções`, em linguagem de usuário; nada de banco, infraestrutura, configuração de servidor, arquivos alterados, pendências, endpoints, IDs do backlog ou marcas de teste; entra só o que o usuário testou, nunca presuma), escreva `deploy/Deploy_<versão>.md`, também em `Documentos/Planejamento/`, com as informações internas (mudanças de banco, configuração no servidor, conferências antes e depois, o que ainda não foi testado), sem IP, endereço ou nome de servidor, dados de teste nem valores de senhas ou segredos em nenhum dos dois, e então zere o `PROXIMA_VERSAO.md`. Formato da versão: `ano.versao_do_banco.sequencia_versao.sequencia_patch`: o 2º número é a versão do banco e sobe uma unidade por release publicado que contém mudanças de banco (não por mudança individual: dez colunas novas e uma tabela no mesmo release contam como uma só), e o `Deploy_<versão>.md` lista o que mudou no banco. A versão atual nunca fica escrita nestas instruções: leia `AppVersion` e `Required` em `Backend/common/dbversion/dbversion.go` (a versão do código), o `PROXIMA_VERSAO.md` (o que está pendente para a próxima) e o último arquivo de `Documentos/Planejamento/releases/` (o que foi publicado por último).
- **Branches e ambientes** (decidido em 2026-10-31): enquanto o sistema está em desenvolvimento, a `develop` é a branch de **homologação** e a VM de testes faz `git pull` dela. A `master` é reservada para **produção**: só recebe, por merge da `develop`, o que o usuário já testou e aprovou como versão estável, com uma tag de versão (por exemplo `v2026.4.5.0`), e o servidor de produção puxa só dela. Nunca mergeie na `master` por conta própria, e correção urgente de produção sai de uma branch a partir da `master` e volta para a `develop`. Hoje a `master` está muito atrás da `develop` e não é usada para publicar. Ao publicar a primeira vez em produção, o banco passa por todas as migrações pendentes de uma vez: teste esse salto numa cópia do banco antes.
- Não edite os `tasks_*.md` (os arquivados e o `tasks_integrations.md`) nem escreva `Historico/log_*.md` a menos que o usuário peça. Os status deles (`[EM-TESTE]`, `[ENTREGUE]`, ...) são históricos: trate-os como informação, não como um fluxo a continuar alimentando.
- **Automação de navegador (`agent-browser`, o navegador embutido, capturas de tela, teste exploratório) só quando o usuário pedir**, ou quando for claramente a única forma de responder à pergunta. Prefira ler código, logs e testes primeiro; é um custo grande de tokens.

Skills (carregadas de `.claude/skills/`): `lumini_hub_backend_architecture`, `lumini_hub_entity_creation`, `lumini_hub_dev_flow` (notas curtas de como trabalhar neste repositório) e `agent-browser` (ver a regra acima); mais os quatro comandos de papel (`po`, `executor`, `revisor`, `release`), que só o usuário aciona.
