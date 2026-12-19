# PROMPT 2 de 2 — EXECUÇÃO: construir a aplicação de integração Loja Integrada ↔ ERP legado

> **Pré-requisito**: a **Etapa 1 (descoberta)** já foi feita com o `PROMPT_1_DESCOBERTA_INTEGRACAO.md` e você aprovou o `docs/ESPECIFICACAO_ALINHADA.md`. Não rode este prompt antes disso.

## Como usar (para você, não faz parte do prompt)

1. Use **a mesma pasta** da Etapa 1 (ela já tem `docs\DOSSIE...`, `docs\ESPECIFICACAO_ALINHADA.md` e `docs\descoberta\` com os retornos e exemplos que você enviou). Abra o Claude Code nela, de preferência em **sessão nova**.
2. Confirme que `docs\ESPECIFICACAO_ALINHADA.md` está com o status **APROVADA** no topo.
3. Cole **tudo o que está abaixo da linha "INÍCIO DO PROMPT"** como primeira mensagem. Se o modelo suportar, comece em modo de planejamento.
4. Quando o modelo pedir credenciais ou nomes de tabelas, responda; ele foi instruído a só parar nesses pontos.
5. **Nunca** cole no prompt, no repositório ou em `docs\` chaves reais da Loja Integrada nem a senha do SQL Server.

Observações sobre a sua captura de tela: (a) as chaves de API cadastradas têm 20 caracteres hex; uma chave de API **sozinha não autentica**, por isso o prompt manda construir um "Loja Integrada simulado" para o desenvolvimento andar até o Personal Token chegar; (b) a loja já tem **Bling (2 chaves), Fidelizar e Integrando.se**; se algum deles já sincroniza pedido/produto/estoque, você pode duplicar pedidos ou brigar por preço/estoque, por isso o prompt traz um **modo observação** (nada é escrito na LI até você liberar).

---

## INÍCIO DO PROMPT

# Missão

Construa, **do zero e de ponta a ponta**, uma aplicação para **Windows** chamada **`lumini-integrador`**: um middleware que sincroniza a **Loja Integrada** (e-commerce, "LI") com o **ERP legado do cliente**, lendo e gravando direto no banco **SQL Server `FOCCO_ERP`**, com **interface web** de configuração, monitoramento e operação manual. Ela roda num **servidor Windows local** do cliente, onde o banco do legado está acessível, e deve funcionar como **serviço do Windows**.

Você tem autonomia para decidir arquitetura, bibliotecas e estrutura, **desde que respeite as restrições deste prompt**. Registre cada decisão relevante em `docs/DECISOES.md` (data, contexto, decisão, motivo). Só interrompa para me perguntar nos pontos da seção 14 ("Quando parar e perguntar"); em todo o resto, decida, siga em frente e registre.

# 1. Leia primeiro (obrigatório)

Esta é a **Etapa 2**. A Etapa 1 (pesquisa e descoberta) já aconteceu. Antes de escrever qualquer código, leia **inteiros**, nesta ordem:

1. `docs/ESPECIFICACAO_ALINHADA.md` — **fonte de verdade**. Foi aprovada por mim e **prevalece sobre o dossiê** quando os dois divergirem.
2. `docs/descoberta/` — pesquisa da LI e técnica, kit SQL, **retornos que eu enviei** (estrutura real das tabelas, notas de exemplo, amostras de pedido) e `PEDIDO_DE_EXEMPLOS.md` com o status de cada item.
3. `docs/DOSSIE_INTEGRACAO_LOJA_INTEGRADA.md` — contexto de negócio e apêndices com o código original do legado (clone de nota, `GetSequencia`, `GravaLog`, devolução). Respeite as etiquetas: **[DECISÃO]** é lei; **[CÓDIGO]** é confiável; **[PESQUISA]** e **[INFERIDO]** só valem se a especificação os confirmou; **[ABERTO]** só vale como **configuração ou ponto de decisão na interface**, nunca como chute escondido no código.

Se `docs/ESPECIFICACAO_ALINHADA.md` não existir ou não estiver marcada **APROVADA**, **pare** e me avise: a Etapa 1 não foi concluída.

Depois da leitura, **antes de codar**, produza `docs/PLANO.md` com: arquitetura, módulos, modelo de dados próprio, máquinas de estado, estratégia de testes, riscos e os marcos da seção 12. Pode seguir em frente sem aprovação, a menos que algo bloqueie.

## Regra de ouro desta etapa: nunca deduzir um cadastro no legado

**Tudo o que a aplicação precisar cadastrar ou gravar no legado a partir da LI** (cliente, endereço, nota/pedido e itens, pagamento/título, produto, vínculo `codint`, reserva/transferência de estoque, cancelamento, qualquer tabela auxiliar) **só pode ser implementado a partir de um exemplo real ou de instruções minhas já registrados na especificação ou em `docs/descoberta/`.** Se faltar, **pare e me peça**, objetivamente: *qual registro de exemplo você precisa (de qual tela/operação do ERP), qual consulta SQL somente leitura devo rodar para lhe entregar, ou qual explicação em texto*. Nunca invente nomes de coluna, valores padrão, códigos ou ordem de colunas. Enquanto o exemplo não chegar, a função correspondente fica **desabilitada na interface**, com a mensagem "falta exemplo/instrução: …", e o pedido afetado fica "pendente de definição" (nunca "erro").

# 2. Restrições inegociáveis

1. **Nunca alterar o schema do legado**: nenhum `CREATE/ALTER/DROP`, trigger, índice, procedure ou coluna criados pela aplicação. A aplicação só faz `SELECT` e `INSERT/UPDATE/DELETE` de dados nas tabelas que já existem. (Exceção combinada: o *campo de vínculo da forma de pagamento* e o cadastro de "Parcelado LI"/vendedor genérico são criados **por mim**, manualmente; a aplicação só os **lê** e **diagnostica** se faltam.)
2. **Segurança de escrita no legado**:
   - Toda gravação no legado ocorre em **transação explícita**, curta, com *rollback* em qualquer erro; uma nota/pedido ou é gravada inteira ou nada é gravada.
   - **Chave global "Modo somente leitura do legado"** (padrão **LIGADO** na primeira execução) e **"Modo simulação (dry-run)"**: no dry-run o sistema monta e valida tudo, mostra o SQL/resultado que **seria** executado e **não grava**. Escrita real só depois de eu desligar explicitamente na interface.
   - **Nenhum campo obrigatório pode ficar NULL** ao inserir nota (o dono avisou que a nota "some" do ERP se isso acontecer). Veja a estratégia de montagem de nota na seção 7.3.
   - Números de nota via `CADSEQ`/`GetSequencia("NOT")` replicado em Go **dentro da transação**, com `WITH (UPDLOCK, HOLDLOCK)` (ver dossiê 5.4) e *application lock* (`sp_getapplock`) em volta da região crítica de criação de nota.
   - Usuário SQL com **permissões mínimas**; documente o *script de permissões* sugerido (para eu rodar), sem a aplicação executá-lo.
3. **Idempotência**: nunca criar duas notas para o mesmo pedido da LI (chave: número/ID do pedido na LI), mesmo com webhook duplicado, reinício, retry ou execução manual repetida. Todo job precisa ser **reexecutável com segurança**.
4. **Segredos** (token LI, senha do SQL Server, segredo do webhook) **criptografados em repouso** (DPAPI do Windows ou AES com chave protegida; justifique), **nunca** em logs, nunca devolvidos inteiros pela API (mostrar mascarado, ex.: `••••a1b2`), nunca no repositório.
5. **Rede**: o painel web escuta em `127.0.0.1` por padrão; acesso pela rede local é opcional e configurável (com TLS opcional). A aplicação só faz conexões **de saída** (à LI e ao SQL Server); o recebimento de webhook é **opcional e desligado por padrão** (ver 7.1).
6. **Não alterar nada na LI até eu liberar**: chave **"Escrita na Loja Integrada habilitada"** (padrão **DESLIGADA**) — com ela desligada o sistema opera em **modo observação** (só lê da LI). Motivo: a loja já tem outras integrações (Bling, Fidelizar, Integrando.se) que podem estar sincronizando os mesmos dados.
7. **Nunca** testar contra o banco de produção. Todo teste automatizado usa banco descartável/sintético.

# 3. Stack (padrão; só desvie com justificativa em `docs/DECISOES.md`)

- **Backend em Go** (1.22+), **um único binário `.exe`** que inclui o painel web embutido (`go:embed`) e roda como **serviço do Windows** (ex.: `github.com/kardianos/service`), com modo console para desenvolvimento. Roteador `chi` ou `gin`, `log/slog` estruturado em JSON com rotação de arquivo.
- **SQL Server do legado**: `github.com/microsoft/go-mssqldb`. Suporte a **autenticação SQL** e **Windows Integrated** (o servidor é Windows). Pool pequeno; `context` com *timeout* em toda consulta; sem ORM de migração sobre o legado (SQL explícito e parametrizado sempre; nada de concatenar valor em SQL).
- **Persistência própria**: **SQLite** em modo WAL via `modernc.org/sqlite` (sem CGO), com migrações versionadas embutidas. Guarda configuração, segredos cifrados, fila/estado de jobs, pedidos da LI (payload cru + interpretado), vínculos de produto, logs de sincronização, auditoria, alertas, cursores. Nada disso toca o legado.
- **Frontend**: React 18 + TypeScript + Vite + **Ant Design v5** (locale `pt_BR`), React Router, TanStack Query, formulários com `react-hook-form` + `zod`, gráficos com `@ant-design/charts` (ou Recharts). Tema claro/escuro. Atualização ao vivo do dashboard por SSE ou polling curto.
- Interface e mensagens em **português do Brasil** (com acentuação correta); identificadores de código em inglês; siglas brasileiras como `CNPJ`/`CPF`/`CEP` ficam como estão.
- **Build**: `Makefile` ou scripts PowerShell (`build.ps1`) que geram o front, embutem e compilam o `.exe` para `windows/amd64`; **instalador por script** (`install.ps1`/`uninstall.ps1`) que registra o serviço, cria pastas (`config`, `data`, `logs`), define reinício automático em falha.

# 4. Contexto de negócio (resumo; o detalhe está no dossiê)

O ERP legado do cliente (parte desktop/Genexus, parte web/Scriptcase+PHP) usa SQL Server `FOCCO_ERP`. O dono do ERP não autorizou integração dentro dele, por isso esta aplicação é externa e fala com o banco. Dois fluxos:

- **Fluxo A — pedidos (LI → legado)**: pedido feito na loja vira **nota/pedido de venda no legado** (`NOTAS`/`NOTAS1`/`NOTAS3`, `tipentsai = 50`, `staentsai = 'D'`) e o estoque é **reservado** (Oficial → Reserva).
- **Fluxo B — catálogo (legado → LI)**: produtos, preço de venda, imagens, variações e (futuramente) estoque saem do legado para a LI. Produto novo no legado (sem `CADPRO.codint`) é **criado na LI** e o ID retornado é **gravado em `CADPRO.codint`**.

# 5. Loja Integrada — como falar com ela

- Base provável da API: `https://api.awsli.com.br/v1` (**[PESQUISA]**, configurável). Endpoints esperados: `/pedido`, `/produto`, `/produto_preco`, `/produto_estoque`, `/categoria`, `/marca`, `/grade`, `/pagamento` (ver dossiê 4.3; os de imagem/variação precisam de confirmação).
- **Autenticação — não está confirmada e eu ainda não tenho o Personal Token** (hoje só consigo cadastrar uma *Chave de API* de 20 caracteres, que **sozinha não autentica**). Portanto:
  - Implemente a autenticação como **estratégia configurável**: (a) *Personal Token* com `Authorization: Basic <token>`; (b) *chave de API + chave de aplicação* com `Authorization: chave_api <KEY> aplicacao <APP_KEY>`; (c) **modelo de header customizável** (template com placeholders). A estratégia ativa escolhe-se na tela de Configurações.
  - Um botão **"Testar conexão com a LI"** executa uma chamada leve e segura (`GET` de 1 pedido ou 1 produto), mostra **status HTTP, tempo, cabeçalhos relevantes (rate limit) e o corpo (mascarado)** e diz qual estratégia funcionou. É assim que descobrirei o formato certo quando o token chegar.
  - O token **expira a cada 90 dias**: guarde `issued_at` e mostre **aviso no dashboard a 15 dias do vencimento** e **alerta crítico** depois de vencido.
- **Rate limit [PESQUISA]**: ~100 req/min por loja. Implemente **limitador de taxa** com *token bucket* configurável, *backoff* exponencial com *jitter* em 429/5xx, *timeouts* e *circuit breaker* (pausa o job e alerta, não martela a API).
- **Desenvolvimento sem token**: construa uma interface `LojaIntegradaClient` com **duas implementações**: a real e uma **simulada** (`fakeli`) que serve pedidos/produtos de **fixtures JSON** e **registra o que receberia** (para testes e para a interface funcionar em modo demonstração, selecionável por configuração `li_mode = real | simulado`). Gere fixtures realistas e **rotule-as como sintéticas** (não invente que são o formato oficial). Inclua uma **ferramenta "Capturar amostra"**: ao rodar contra a LI real, salva (com dados pessoais mascarados) o JSON cru de pedidos/produtos/webhooks em `data/amostras/`, para eu devolver a você como referência de formato.
- **Modo observação**: com `li_write_enabled = false` qualquer chamada de escrita à LI (`POST/PUT/DELETE`) é **bloqueada na camada do cliente** e registrada como "bloqueada pelo modo observação" (o job fica `aguardando liberação`, sem erro).

# 6. Banco legado — o que a aplicação precisa saber e descobrir

O dossiê (seção 5 e apêndices) descreve o que se conhece. **Várias coisas estão marcadas [INFERIDO]/[ABERTO]** e **não podem ser adivinhadas**. Portanto, construa:

1. **Mapeamento configurável de nomes** (tabelas/colunas) para tudo que não está confirmado, com valores padrão do dossiê onde existirem e **validação no início** (a aplicação confere se cada tabela/coluna existe e tem o tipo esperado, e mostra o resultado na tela *Diagnóstico*): tabela/colunas de **vendedor**, de **formas de pagamento** (incluindo o **campo de vínculo com a LI**), de **cliente**, de **saldo de estoque**, de **categoria/imagens/variações** do produto, tabela de **preço por tabela** (`CADPRO2`: `premarven`, `codtabpre`), local de armazenamento (`LOCARM`) e empresa (`CENCUS`).
2. **Explorador de schema somente leitura** (tela *Descoberta*): lista tabelas e colunas via `INFORMATION_SCHEMA`, mostra amostras limitadas (`TOP N`, **sem expor dados pessoais por padrão**) e permite comparar **uma nota existente** com a nota que a aplicação geraria (diff campo a campo). É a ferramenta para fechar as pendências técnicas do dossiê (seção 13, itens 7–11).
3. **Inspetor do `LogAltera`**: mostra as últimas linhas, os tipos (`TipoAlt`) em uso e **permite ver, depois de eu alterar um preço no ERP, exatamente o que foi gravado**. **Atenção ao [INFERIDO] do dossiê 5.5**: `DatFimAlt` tem granularidade de dia; o **cursor do polling deve ser `codAltera`** (sequencial), com a opção de trocar o critério por configuração. Guarde o cursor no SQLite.
4. **Nada de chutar**: onde faltar informação, a funcionalidade correspondente fica **desabilitada com explicação clara** na interface ("falta mapear X em Configurações → Mapeamento do legado").

# 7. Funcionalidades — regras de negócio

## 7.1 Entrada de pedidos
- **Dois modos, escolhidos em Configurações** (ambos alimentam o *mesmo* pipeline idempotente):
  - **Polling do `GET /pedido`** (padrão): não exige URL pública; intervalo configurável; usa cursor de "atualizado desde" quando a API permitir, senão compara situação/último visto.
  - **Receptor de webhook** (opcional, desligado por padrão): `POST /webhooks/loja-integrada` para **Pedido Criado/Editado** apenas. Segredo aceito **tanto por header `X-Webhook-Secret` quanto por query string `?secret=`** (ainda não sei qual a LI permite). **Com segredo vazio, rejeitar** (não aceitar tudo). Persistir o payload cru antes de qualquer processamento.
- Todo evento/pedido vai para a **tabela de pedidos da LI no SQLite** (payload cru + campos extraídos + situação LI + estado interno), com **chave única = identificador do pedido na LI**.
- **Resolução dos itens**: mapear item do pedido → `CADPRO` por configuração (`codint` = ID do produto na LI; ou SKU = `codpro`; ou por tabela de vínculo). Item sem correspondência deixa o pedido em **"pendente de vínculo"** (ação manual na UI), sem criar nota parcial.

## 7.2 Reação por situação do pedido [DECISÃO — dossiê 6.1]
| Situação LI | Ação |
|---|---|
| **Criado** | Cria a **nota de venda** no legado e **reserva estoque** Oficial → Reserva. |
| **Pago** | Marca como **pré-venda pendente de faturamento no Caixa** (mesma fila/mecanismo de uma venda de balcão não faturada; **sem** status novo, **sem** faturar, **sem** mexer em estoque além da reserva). |
| **Cancelado** | **Devolve** a quantidade reservada ao estoque Oficial (e marca a nota conforme o mecanismo do legado, a confirmar na *Descoberta*). |
| **Enviado / Entregue** | **Só log.** |
| **Devolvido** | **Só log**; devolução é manual na loja. |

Os códigos/nomes exatos de situação da LI **não estão confirmados**: torne o **mapeamento situação-LI → ação** configurável (tabela editável na UI, com padrão para os nomes mais prováveis) e **registre toda situação desconhecida** como alerta em vez de ignorar.

**Modo de liberação (configurável, padrão MANUAL)**: `automatico` (processa sozinho) ou `manual` (o pedido fica em **"aguardando liberação"** no dashboard até um operador clicar **Liberar**). Funciona por **ação**: dá para liberar "criar nota" automaticamente e exigir manual para "cancelar/devolver estoque", por exemplo.

## 7.3 Montagem da nota no legado
- Implemente uma interface `NoteBuilder` com a estratégia **`TemplateClone` como padrão**: *clonar uma nota-modelo* (número de nota modelo configurável, `tipentsai = 50`), exatamente no padrão do apêndice B do dossiê (`SELECT * INTO #temp … UPDATE … INSERT INTO … SELECT * FROM #temp`), sobrescrevendo só o que vem do pedido (cliente, itens, valores, datas, observação, usuário/origem). Isso evita campos NULL e problemas de ordem de coluna. Aceite também uma estratégia `ExplicitColumns` (lista de colunas explícita) para o caso de o clone não servir.
- **Vendedor padrão** (`CodVendedorPadrao`, configurável com *select* alimentado pelo legado): do cadastro dele vêm **centro de custo, local de armazenamento, tipo de nota (`codtipnot`) e tabela de preços**. Não crie campos separados para esses valores.
- **Itens**: preço do item = preço do pedido da LI (o que o cliente pagou); registre também `valunitabpre` da tabela do vendedor para referência. Considere promoção (`VMAIS_Preco_Promocao`) **apenas** como informação/diagnóstico, não para sobrescrever o preço pago.
- **Pagamento (`NOTAS3`)**: o de-para **forma de pagamento LI → forma de pagamento do legado** vive **num campo da tabela de formas de pagamento do próprio legado** (a aplicação só **lê**). Pedido **parcelado** vira a forma de pagamento especial **"Parcelado LI"** com **um único título a receber**; o financeiro baixa manualmente. Forma de pagamento da LI sem vínculo no legado ⇒ pedido em **"pendente de vínculo de pagamento"** (ação manual).
- **Totais/impostos/CFOP**: o ERP chama `CalculaNota`, `GravaEtapa` e `AplicaCFOP*` **depois** de inserir (dossiê 5.3/10). **Não chute impostos.** Implemente como **estratégia configurável**: (1) **padrão**: gravar a nota em digitação (`staentsai='D'`) com os valores de item/frete/desconto corretos e **sinalizá-la como "requer cálculo no ERP"** para o operador abrir e finalizar no ERP; (2) cálculo básico de totais no app, **somente** para colunas que a *Descoberta* confirmar contra uma nota real; (3) ponto de extensão para chamar procedimento do legado, se eu informar qual. Documente em `docs/LACUNAS.md` exatamente o que ficou sem cálculo.
- **Cliente do pedido** (decisão e exemplos na `ESPECIFICACAO_ALINHADA.md`; **sem exemplo de cadastro de cliente, aplique a regra de ouro da seção 1**): a nota exige o cliente (`clientsai`). Implemente as estratégias configuráveis que a especificação aprovou, no mínimo: (a) buscar cliente existente por **CPF/CNPJ**; (b) se não achar, **cadastrar** cliente mínimo (somente se o mapeamento da tabela de clientes estiver configurado e validado); (c) **cliente genérico "consumidor web"** configurável + dados reais do comprador na observação da nota. Padrão: (a) e, se falhar, (c). Trate **endereço de entrega e frete** (`valfreentsai`) como campos a mapear na *Descoberta*, sem inventar colunas.
- **Reserva de estoque**: o fluxo é **Oficial → Reserva** com `codlocarm_reserva` configurável (o "oficial" vem do vendedor padrão). Antes de reinventar, **investigue na *Descoberta*** se a própria nota já tem mecanismo de reserva (`LocArmReserva`, `transestreserva`, `transretreserva`, dossiê 5.2/13.9) e prefira usar o mecanismo do legado; só implemente transferência própria se necessário e **marcado como estratégia**.
- **Pré-condições** (checadas no *Diagnóstico* antes de permitir escrita): vendedor padrão existe; local de reserva existe; empresa existe; campo de vínculo de pagamento existe; "Parcelado LI" cadastrada; nota-modelo existe; usuário SQL tem as permissões necessárias.

## 7.4 Sincronismo de produtos (legado → LI) [DECISÃO — dossiê 6.2]
- **Detecção de mudanças**: polling do `LogAltera` com intervalo **configurável (`PollingIntervalSeconds`, padrão 60 s)**; **sem trigger no legado**. Tipos relevantes: `P` (produto) e `V` (preço de venda); **`U` (custo) nunca vai para a LI**. Cursor por `codAltera` (ver seção 6.3). Agrupe (*debounce*) várias linhas do mesmo produto numa só atualização.
- **O que sincroniza**: preço de **venda**, nome, descrição, categoria, imagens, variações/grade. **Estoque**: ver 7.5.
- **Produto novo** (sem `CADPRO.codint`): `POST /produto` na LI, **grava o `codint` retornado em `CADPRO.codint`** (em transação, com verificação para não criar produto duplicado se a gravação do `codint` falhar depois do `POST`; mantenha tabela de vínculo no SQLite com estado "criado na LI, aguardando gravar codint" para recuperar). Detectar "produto sem `codint`" por **varredura periódica configurável** (`CADPRO WHERE codint IS NULL OR codint = ''`, com limite e filtro de elegibilidade configurável) **além** do `LogAltera`.
- **Erros**: *retry* automático na rodada seguinte com *backoff*, limite de tentativas configurável, depois **"falha — requer atenção"** com mensagem clara; tudo em `sync_logs` e visível no dashboard. Nunca perder um item: **dead-letter queue** com reprocessamento manual.
- **Escrita na LI** só com `li_write_enabled = true`.

## 7.5 Estoque (funcionalidade **bloqueada por decisão de negócio**)
A política de **prioridade físico × virtual** e **qual valor de estoque enviar** à LI **não estão decididas** (dossiê 13.1). Construa o módulo **completo, mas desligado por padrão**, com **política configurável**: `desligado` (padrão) · `saldo_oficial_cru` · `colchao_fixo` (subtrai N unidades) · `colchao_percentual` (subtrai X%) · `nao_enviar_se_abaixo_de_N`. Mostre na UI o **saldo no legado × valor que seria enviado × valor atual na LI**, e permita **sincronizar manualmente** produto a produto ou em lote. **A fonte do saldo no legado é desconhecida** (o `LogAltera` não tem tipo de estoque): deixe o *provedor de saldo* **plugável e configurável** (consulta/visão SQL informada por mim, validada na *Descoberta*) e documente a necessidade em `docs/LACUNAS.md`.

# 8. Interface web

Menu e telas (todas com busca, filtros, ordenação, paginação **no servidor**, ações em lote onde fizer sentido, e **ID do registro como primeira coluna** nas listas):

1. **Primeiro uso / Checklist**: assistente guiado (conexão SQL, conexão LI, pré-condições, mapeamentos, modos de segurança), com o estado de cada item (ok / pendente / erro).
2. **Dashboard** (tempo real): saúde das conexões (LI, SQL Server, scheduler, fila); **KPIs** (pedidos recebidos/importados/falhos hoje e no período, produtos sincronizados, falhas abertas, itens na fila, tempo do último ciclo, taxa de sucesso); **gráficos** (volume por hora/dia, sucesso × falha, latência); **alertas** (token a vencer/vencido, falhas repetidas, circuit breaker aberto, modo observação ativo, somente leitura/dry-run ativos, mapeamentos faltando); últimos eventos.
3. **Pedidos**: lista com situação LI, estado interno (recebido → validado → aguardando liberação → nota criada → reservado → pré-venda pendente → concluído / cancelado / erro / pendente de vínculo), detalhe (payload cru, itens mapeados, nota gerada, linha do tempo), ações: **Liberar**, **Reprocessar**, **Forçar nova leitura da LI**, **Cancelar processamento**, **Marcar como tratado manualmente**, **Resolver vínculo** (escolher produto/forma de pagamento/cliente), **Simular (dry-run)** mostrando o diff da nota.
4. **Produtos**: vínculo `codpro` ↔ ID LI, estado de sincronização, última sincronização, diferenças (legado × LI), ações: **Sincronizar agora** (um ou em lote), **Criar na LI**, **Re-sincronizar preço/dados**, **Vincular manualmente**, **Ignorar produto**.
5. **Estoque**: saldos (7.5), política ativa, ações manuais; claramente marcado como **desabilitado** enquanto a política estiver `desligado`.
6. **Fila e Logs**: jobs (pendentes, em execução, falhos, dead-letter) com **reprocessar/cancelar**; `sync_logs` e eventos de webhook com filtros (tipo, direção, status, período) e **exportação CSV**; trilha de **auditoria** de toda ação manual (quem, quando, o quê).
7. **Configurações** (formulários validados, abas): **Loja Integrada** (modo real/simulado, base URL, estratégia de autenticação, token/chaves mascarados, `issued_at`, rate limit, **Testar conexão**, **Capturar amostra**, `li_write_enabled`); **Legado SQL Server** (servidor, porta, banco, autenticação SQL/Integrada, timeout, **Testar conexão**, somente leitura, dry-run); **Pedidos** (modo polling/webhook, intervalo, segredo do webhook, modo de liberação por ação, mapeamento situação → ação); **Nota no legado** (vendedor padrão com *select*, empresa, local de reserva, nota-modelo, estratégia de montagem/totais/cliente/reserva); **Pagamento** (visualização do de-para lido do legado, checagem de "Parcelado LI"); **Produtos** (intervalo do polling, tipos de `LogAltera`, critério de cursor, filtros de elegibilidade, varredura de produtos sem `codint`); **Estoque** (política); **Mapeamento do legado** (nomes de tabelas/colunas); **Alertas** (limiares, e-mail opcional por SMTP para alertas críticos); **Usuários do painel**.
8. **Diagnóstico**: checagem de pré-condições (seção 7.3), versão, uptime, espaço em disco, tamanho do SQLite, últimos erros, **baixar pacote de suporte** (logs + configuração sem segredos).
9. **Descoberta (schema do legado)**: explorador somente leitura, inspetor do `LogAltera`, comparador de notas (seção 6).
10. **Ajuda**: guia de operação (o que significa cada estado/alerta), glossário e links.

Acesso ao painel: **login local** (senha com *hash* forte, 1º acesso cria o administrador), sessão segura, proteção CSRF, *rate limit* no login, perfis simples (`admin` e `operador`: operador não altera configurações nem desliga modos de segurança). Toda ação que escreve no legado ou na LI exige **confirmação explícita** e vai para a auditoria. Acessível (teclado, contraste), responsivo, tema claro/escuro.

# 9. Modelo de dados próprio (SQLite) — mínimo esperado

`settings` (chave/valor tipado) · `secrets` (cifrados) · `users` · `audit_log` · `li_orders` (id LI único, payload cru, campos extraídos, situação LI, estado interno, nota gerada `tipentsai/nroentsai`, tentativas, última mensagem) · `order_events`/`order_timeline` · `webhook_events` · `product_links` (`codpro`, `li_product_id`, `li_sku`, estado, hashes do último payload enviado, última sincronização) · `jobs` (fila: tipo, alvo, estado, tentativas, próxima execução, erro) · `sync_logs` · `cursors` (ex.: último `codAltera`) · `stock_snapshots` (saldo legado × enviado × lido na LI) · `alerts` · `samples`. Migrações versionadas embutidas; backup automático do arquivo (rotação configurável).

# 10. Qualidade e testes

- **Testes unitários** das regras de negócio (máquina de estados, mapeamentos, idempotência, política de estoque, expiração do token, limitador de taxa, montagem de nota com *fakes*).
- **Testes de integração** da camada do legado contra um **SQL Server descartável em contêiner** (Docker) com **schema sintético reduzido** (tabelas `CADSEQ`, `LogAltera`, `LOCARM`, `CENCUS`, versões mínimas de `NOTAS`/`NOTAS1`/`NOTAS3`, `CADPRO`, vendedor, forma de pagamento), claramente rotulado como **sintético**; o teste **pula** se o contêiner não estiver disponível. Inclua teste de concorrência do `GetSequencia` (N goroutines, sem números repetidos) e de *rollback* em falha no meio da gravação.
- **Testes do cliente LI** contra o `fakeli` (inclui 429/5xx/timeout, paginação, modo observação bloqueando escrita).
- **Testes da API e do front** (smoke/e2e leve) cobrindo login, configuração, teste de conexão, listagem e ação de **Liberar** pedido em dry-run.
- `go vet`, `staticcheck` e *lint* do front sem erros; cobertura mínima razoável nas regras de negócio. Cada marco só fecha com **build e testes verdes**.

# 11. Documentação a entregar

`README.md` (visão, requisitos, instalação, build) · `CLAUDE.md` do projeto (convenções, comandos, regras de segurança deste prompt) · `docs/PLANO.md` · `docs/DECISOES.md` · `docs/LACUNAS.md` (o que depende de informação que não tenho: estoque, totais/CFOP, cliente, nomes de tabela, formatos da LI) · `docs/OPERACAO.md` (runbook: instalar como serviço, trocar token, o que fazer em cada alerta, como ligar escrita com segurança, restaurar backup) · `docs/SQL_PERMISSOES.md` (permissões mínimas sugeridas) · `docs/ROTEIRO_VALIDACAO.md` (passo a passo para eu validar contra o legado e a LI reais, na ordem: token → amostra de pedido → inspetor do `LogAltera` → comparar nota → dry-run → escrita real controlada).

# 12. Marcos (execute em ordem; commit por marco; cada um com critérios de aceite)

- **M0 — Fundação**: repositório, estrutura, `CLAUDE.md`, `docs/PLANO.md`, scripts de build, CI local (`make test`).
- **M1 — Núcleo**: SQLite + migrações, `settings`/`secrets` cifrados, auth do painel, API base, shell do front, tema, i18n. *Aceite*: login, salvar/ler configuração com segredo mascarado.
- **M2 — Legado**: conexão SQL Server, *application lock*, `GetSequencia` correto e testado, mapeamento configurável, **Diagnóstico** e **Descoberta**, inspetor do `LogAltera`. *Aceite*: telas funcionando contra o contêiner sintético; nenhuma escrita possível com somente leitura ligado.
- **M3 — Loja Integrada**: interface do cliente, `fakeli`, estratégias de autenticação, limitador/backoff/circuit breaker, **Testar conexão**, **Capturar amostra**, modo observação. *Aceite*: tudo funciona em modo simulado; bloqueio de escrita comprovado por teste.
- **M4 — Pedidos (entrada)**: polling e webhook opcional, pipeline idempotente, resolução de itens, tela Pedidos, modo de liberação. *Aceite*: pedido duplicado nunca gera duas entradas; estados corretos.
- **M5 — Nota no legado**: `NoteBuilder` (`TemplateClone`), cliente, pagamento/"Parcelado LI", reserva, **dry-run com diff**, **Liberar**. *Aceite*: nota sintética criada em transação única; *rollback* testado; nenhum NULL.
- **M6 — Situações**: Pago/Cancelado/Enviado/Entregue/Devolvido conforme 7.2, mapeamento configurável, alertas de situação desconhecida.
- **M7 — Produtos**: motor do `LogAltera`, preço, dados, criação com `codint`, imagens/variações, retry/dead-letter, tela Produtos.
- **M8 — Estoque**: módulo completo desligado por padrão, política configurável, provedor de saldo plugável, tela Estoque.
- **M9 — Dashboard e alertas**: KPIs, gráficos, tempo real, alertas (inclui token), e-mail opcional, exportações, auditoria.
- **M10 — Windows**: serviço, instalador/desinstalador, logs com rotação, backup do SQLite, reinício automático, teste de reinício/queda sem perda de jobs.
- **M11 — Fechamento**: documentação completa, `docs/ROTEIRO_VALIDACAO.md`, revisão de segurança (segredos, SQL parametrizado, CSRF, permissões), varredura de TODOs, **relatório final** do que foi feito, do que não foi e dos riscos residuais.

# 13. Convenções de trabalho

- Trabalhe em marcos pequenos; **commits** claros por marco (sem `--no-verify`); mantenha o `main` sempre compilando e com testes verdes.
- Ao encontrar uma ambiguidade do dossiê, **decida, registre em `docs/DECISOES.md` e deixe configurável** quando fizer sentido; nunca esconda suposição no código.
- Não invente dados reais (tabelas, colunas, códigos de situação, formatos da LI): marque como **sintético/assumido** e deixe **configurável e validado em tempo de execução**.
- Código simples e legível; sem abstrações especulativas; comentários só onde o *porquê* não é óbvio.
- Mensagens de erro para o operador em português claro, com **o que fazer a seguir**.

# 14. Quando parar e perguntar (somente nestes casos)

0. **Falta exemplo ou instrução de como cadastrar/gravar algo da LI no legado** (regra de ouro, seção 1): peça o exemplo, a consulta SQL somente leitura ou a explicação; não deduza.
1. Preciso de **credenciais ou dados reais** que você não tem (token/chaves da LI, conexão do SQL Server, nome real de tabela/coluna que a *Descoberta* não resolveu).
2. Uma decisão de **negócio** do dossiê marcada **[ABERTO]** precisaria ser tomada para continuar **e** não puder virar configuração.
3. Uma ação **destrutiva ou irreversível** fora do projeto (apagar dados, alterar o legado, publicar algo).
4. Você descobrir que uma premissa central do dossiê é **falsa** (por exemplo, que o `LogAltera` não serve como fonte de mudanças): explique a evidência e proponha a alternativa.

Quando parar, faça **uma pergunta objetiva por vez**, com sua recomendação.

# 15. Definição de pronto

A aplicação instala como serviço Windows a partir do `.exe`; o painel abre e guia o primeiro uso; em **modo simulado** e **somente leitura/dry-run** todo o fluxo (pedido → nota simulada → situações; `LogAltera` → produto) funciona e é demonstrável no dashboard; em **modo real** com as chaves de segurança liberadas, ela cria notas e sincroniza produtos conforme o dossiê, **sem alterar o schema do legado**, **sem duplicar pedidos**, com **auditoria**, **alertas** e **ações manuais** completas; a documentação permite que outra pessoa instale, opere e valide.

Comece agora pela leitura do dossiê e pela produção de `docs/PLANO.md`; em seguida execute o **M0**.

## FIM DO PROMPT
