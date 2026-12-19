# Dossiê — Integração Loja Integrada ↔ ERP legado (FOCCO_ERP / SQL Server)

> Documento único, autossuficiente, para iniciar o **projeto separado** de integração. Consolida tudo o que existe no repositório Lumini Hub (planejamento, decisões, histórico, código da Fase 1 e o código que foi removido, exemplos do sistema legado) e o que foi pesquisado sobre a Loja Integrada. Gerado em **2026-11-13**.
>
> **Como ler os níveis de confiança** (usados ao longo do texto):
> - **[DECISÃO]**: decidido com o usuário, registrado no planejamento.
> - **[CÓDIGO]**: confirmado lendo código real (exemplos do legado ou código do Lumini Hub).
> - **[PESQUISA]**: vem de pesquisa na internet; a fonte vem junto. Pode estar desatualizado.
> - **[INFERIDO]**: dedução minha ao ler o material; **precisa ser validada** no banco/na API reais.
> - **[ABERTO]**: ainda sem resposta.
>
> Os apêndices (A–E) no fim trazem o código original na íntegra.

---

## 1. Resumo executivo

- **O que é**: um middleware que (a) importa os pedidos feitos na **Loja Integrada** (e-commerce do cliente) para o **ERP legado do cliente**, gerando notas/pedidos de venda direto no banco **SQL Server `FOCCO_ERP`**, e (b) mantém **produtos, preços e (futuramente) estoque** da loja virtual atualizados a partir do legado.
- **Por que existe**: o dono do ERP legado não autorizou integrar a Loja Integrada dentro do ERP. O cliente é atendido diretamente pelo desenvolvedor, que decidiu criar um serviço externo que fala com o banco do legado enquanto o novo ERP (Lumini Hub) é construído. Quando o Lumini Hub substituir o legado, esse serviço passa a falar com o Postgres do Lumini Hub em vez do SQL Server.
- **Estado**: a **Fase 1** (infraestrutura) foi implementada no Lumini Hub e continua no código. A **Fase 2** (a lógica de verdade) foi **escopada em 2026-09-27**, decomposta em backlog (EPIC INT-1, 28 tarefas) e **pausada em 2026-10-01**: o acesso ao SQL Server passa a ser feito por uma **aplicação separada, rodando no servidor do legado do cliente** — que é o projeto que este dossiê quer iniciar. Em 2026-10-30 a camada de leitura do SQL Server foi **removida** do Lumini Hub (INT-002).
- **O que já está decidido** (resumo; detalhes na seção 9): autenticação por **Personal Token** da LI; só webhooks de **Pedido**; um **vendedor genérico** configurável resolve tipo de nota/centro de custo/tabela de preços/local; **polling** do `LogAltera` (sem trigger no legado) com intervalo **configurável (padrão 60 s)**; **retry + log de erro**; forma de pagamento "**Parcelado LI**" com título único a receber; de-para de forma de pagamento **dentro do próprio legado**.
- **O que NÃO está decidido** (seção 13): política de prioridade de estoque físico × virtual (e qual valor de estoque mandar à LI), regra de emissão de nota fiscal/despacho do pedido pago, header × query string para o segredo do webhook, e vários pontos técnicos do legado que identifiquei ao ler o código (cursor do `LogAltera`, cálculo de totais/impostos da nota, fonte do estoque).

---

## 2. Contexto de negócio

- **Cliente**: rede de lojas de iluminação/decoração com várias lojas/empresas (ver seção 8.6). Opera um ERP legado **parte desktop, parte web**, sobre SQL Server (`FOCCO_ERP`). A parte desktop tem código **Genexus** (exemplo `GravaLog_Genexus.cs`); a parte web tem telas em **Scriptcase/PHP** (`sc_lookup`, `sc_exec_sql`, variáveis de sessão `[usr_login]`, `[usr_loja]`, `[usr_local]`). O desenvolvedor (usuário) mantém esse ERP há muito tempo e faz a migração dele para web.
- **Restrição**: o **dono do ERP legado não autorizou** a integração direto no sistema web novo "por motivos dele". Por isso o serviço é externo e conversa com o banco.
- **Loja virtual**: Loja Integrada, **já no ar mas sem movimento real** (em 2026-09-27) — na prática serve de sandbox informal, já que a LI não tem ambiente de homologação confirmado. O usuário acessa o painel com login de **colaborador/administrador**, não o do **dono**; só o dono consegue gerar o Personal Token (e ele topou gerar/renovar quando pedido).
- **Decisões de produto já tomadas**: manter a Loja Integrada como loja virtual (descartada a ideia de construir loja própria, 2026-07-17).
- **Plano geral para os sócios** (`Documentos/Diversos/plano_geral_socios.md`) coloca "Integração da Loja Integrada: conectar o site ao banco de dados atual (SQL Server) para evitar problemas no fluxo de vendas imediato" como parte da Fase 1 do projeto, junto de estruturação de filiais e CRM.

### 2.1 Cronologia

| Data | Fato |
|---|---|
| 2026-06-22 | Plano inicial prevê "conectores de sincronismo da Loja Integrada e SQL Server". |
| 2026-07-17 | Sessão de design (feita em outra ferramenta, transcrita em `Documentos/Diversos/Lumini Hub Project Initiation.md`): escopo do middleware, schema do legado (exemplos de código), `codint`, `codtipnot`, locais Oficial/Reserva. Mesmo dia: **Fase 1 implementada** no Lumini Hub. |
| 2026-09-13 | Integrações separada do CRM em módulo próprio (Módulo 9). |
| 2026-09-27 | **Fase 2 escopada** (autenticação, webhooks por status, produtos, configuração da nota) e decomposta em backlog **INT-1**. |
| 2026-10-01 | **Módulo pausado**: acesso ao legado virá de aplicação separada no servidor do cliente. |
| 2026-10-30 | **INT-002**: camada de leitura do SQL Server removida do Lumini Hub (código, rotas `/legacy/*`, driver, variáveis `MSSQL_*`). As chaves `codlocarm_*` e `codemp` seguem em `integration_configs`, mas a tela não as edita mais. |

---

## 3. Visão geral da solução

```mermaid
graph LR
    LI[Loja Integrada<br>e-commerce] -- "webhook Pedido (Criado/Editado)" --> MW[Middleware de integração]
    MW -- "REST: produto, preço, estoque, (pedido)" --> LI
    MW -- "INSERT notas/itens/pagamento<br>+ reserva de estoque" --> SQL[(SQL Server<br>FOCCO_ERP)]
    SQL -- "polling LogAltera<br>(produto/preço/...)" --> MW
    MW --> PG[(Postgres próprio:<br>config, sync_logs,<br>webhook_events, product_mappings)]
```

**Fluxo A — Pedidos (Loja Integrada → legado)**
1. Cliente compra na LI; a LI dispara webhook "Pedido Criado" (e depois "Pedido Editado" a cada mudança de situação).
2. O middleware grava o payload cru (`WebhookEvent`), valida o segredo e processa por status (tabela da seção 9.3).
3. Em "Criado": gera **nota de venda no legado** (`NOTAS`/`NOTAS1`/`NOTAS3`) e **reserva o estoque** (Oficial → Reserva).

**Fluxo B — Catálogo (legado → Loja Integrada)**
1. O legado grava toda alteração relevante em **`LogAltera`** (produto, preço de venda, custo, etc.).
2. O middleware faz **polling** dessa tabela num intervalo curto e configurável, e empurra as mudanças para a REST API da LI (produto, preço, imagens, variações; estoque fica **pendente de decisão**).
3. Produto novo no legado (sem `CADPRO.codint`) é **criado na LI automaticamente**, e o ID retornado é gravado de volta em `CADPRO.codint`.

---

## 4. Loja Integrada — o que sabemos da plataforma

### 4.1 Autenticação (há **dois modelos** e **uma divergência** a resolver)

| Modelo | Como obtém | Observações |
|---|---|---|
| **Personal Token** [PESQUISA] | O **dono/proprietário** gera em *Configurações > Chave para API* | Autosserviço, sem aprovação. Exige plano pago. Até 5 tokens ativos por loja. **Expira a cada 3 meses (90 dias)** e precisa ser renovado manualmente. O botão fica **desabilitado** para login de colaborador/admin. Autentica sozinho. |
| **Chave de API + Chave de Aplicação (App Key)** [PESQUISA] | Chave de API: o lojista cadastra no painel. App Key: **formulário** à equipe da LI (`integrador@lojaintegrada.com.br`), aprovação em **5–10 dias úteis**; pede IPs de origem e finalidade | Modelo de parceiro/integrador multi-loja. A Chave de API **sozinha não autentica nada**. |

- Fontes oficiais citadas no planejamento: [Como gerar chaves de API e o personal token](https://ajuda.lojaintegrada.com.br/pt-BR/articles/931152-como-gerar-chaves-de-api-e-o-personal-token-chave-de-aplicacao-da-minha-loja), [Como obter a Chave de Aplicação](https://ajuda.lojaintegrada.com.br/pt-BR/articles/5360466-como-obter-a-chave-de-aplicacao-para-integrar-com-a-loja-integrada), [Como utilizar a API](https://ajuda.lojaintegrada.com.br/pt-BR/articles/12500189-como-utilizar-a-api-da-loja-integrada-para-automacoes-e-integracoes).
- **[DECISÃO] (2026-09-27)**: usar **Personal Token** (loja única, sem fila de aprovação). O dono confirmou que gera/renova quando pedido. Header registrado no planejamento: `Authorization: Basic <token>`.
- **⚠ Divergência [ABERTO]**: em pesquisa feita hoje, fontes de terceiros ([LinkAPI](https://developers.linkapi.solutions/docs/lojaintegrada), [AnythingMCP](https://anythingmcp.com/guides/loja-integrada-to-mcp)) descrevem a API **base `https://api.awsli.com.br/v1`** autenticada com **chave de API + chave de aplicação** juntas no header, algo como `Authorization: chave_api <KEY> aplicacao <APP_KEY>`, e dizem que o Personal Token (Basic) **não** é usado por aquele conector. Ou seja: **o header exato do Personal Token não está confirmado em fonte oficial legível**. A documentação oficial nova (`api-docs.lojaintegrada.com.br`) é renderizada em JavaScript e não pôde ser lida por fetch simples. **Primeiro teste do projeto**: gerar o token com o dono e testar `GET https://api.awsli.com.br/v1/pedido` com os dois formatos de header.
- **Janela de expiração [DECISÃO]**: o sistema deve **avisar 15 dias antes** de o token completar 90 dias (guardar `LiPersonalTokenIssuedAt`), senão a sincronização para em silêncio.
- **Rate limit [PESQUISA, não reverificado]**: 100 req/min por loja e 3.000 req/min por aplicação (anotado na sessão de design de 2026-07-17).

### 4.2 Webhooks [PESQUISA]

Fonte: [Como configurar webhook](https://ajuda.lojaintegrada.com.br/pt-BR/articles/9655071-como-configurar-webhook).

- Só existem **duas categorias**: **Produto** (Criado, Editado) e **Pedido** (Criado, Editado).
- **Não há webhook por status** (pago, cancelado, enviado...). Qualquer mudança de situação chega como **"Pedido Editado"**, com a situação nova dentro do payload.
- **[DECISÃO]**: assinar **só Pedido (Criado + Editado)**. Produto não é assinado (o fluxo de catálogo vai no sentido contrário).
- A assinatura é feita **manualmente no painel da LI** (não é código). A documentação de registro de webhook está descrita dentro do fluxo de parceiro/App Key; **não há confirmação** de que o Personal Token basta para registrar webhook.
- **Segredo do webhook [ABERTO]**: o endpoint do Lumini Hub valida o header `X-Webhook-Secret`, mas **não há confirmação** de que a LI permite header customizado ao cadastrar a URL de callback. Plano: o usuário tenta cadastrar na prática; se não der, o segredo passa a viajar na query string (`...?secret=XXXX`). A tarefa INT-1.4.1 previa aceitar **os dois** formatos.
- **Alternativa sem webhook [INFERIDO]**: como o middleware roda no servidor do cliente (talvez sem URL pública), uma opção é **fazer polling do `GET /pedido`** da LI em vez de depender de webhook. Ver seção 11.

### 4.3 Endpoints REST [PESQUISA, fonte de terceiro, a confirmar]

Fonte: [LinkAPI — Loja Integrada](https://developers.linkapi.solutions/docs/lojaintegrada). Base provável: `https://api.awsli.com.br/v1`.

| Recurso | Endpoint | Métodos |
|---|---|---|
| Produto (nome, descrição, categoria) | `/produto` | GET / POST / PUT |
| Preço | `/produto_preco` | GET / PUT |
| Estoque | `/produto_estoque` | GET / PUT |
| Pedido | `/pedido` | GET / PUT |
| Categoria / Marca / Grade (variações) | `/categoria`, `/marca`, `/grade` | GET |
| Pagamentos habilitados na loja | `/pagamento` | GET |
| Integração (criação de pedido/nota) | `/integration` | POST / PUT (provavelmente desnecessário aqui) |

Os endpoints exatos de **imagens** e **variações** não estavam na fonte usada: confirmar na implementação.

### 4.4 Forma de pagamento no pedido [PESQUISA]

Fonte: blueprint descontinuado da API v1 (`https://jsapi.apiary.io/apis/lojaintegrada.apib`, arquivo texto de ~120 KB).

- Um pedido tem `pagamentos[]`; cada item aponta para um `forma_pagamento` com um **`codigo` fixo por loja** (ex.: `"pagseguro"`, `"entrega"`, `"pagamento_digital"`, `"paypal"`), de um catálogo consultável em `GET /pagamento` (cada loja habilita as suas; **não** é um catálogo universal).
- Há também `pagamento_tipo` (ex.: `"bankInvoice"`) e `bandeira` (do cartão).
- **Não foi encontrado campo de número de parcelas** no pedido (pode ficar só no gateway: PagSeguro, Mercado Pago). Isso vem de uma API **antiga/descontinuada**; pode ter mudado na atual.

### 4.5 Ambiente de testes

Não há sandbox/homologação oficial confirmado ([relatos na comunidade pedindo um](https://comunidade.lojaintegrada.com.br/t/sandbox-para-desenvolvimento-de-integracao-via-api/52714)). Mitigação [DECISÃO]: a loja do cliente está no ar **sem movimento real**, então testar com pedidos manuais na própria loja.

### 4.6 O que não foi possível verificar
Formato do **payload real do webhook** de Pedido, estrutura completa do objeto `pedido` (itens, cliente, endereço, frete, situação, número) e dos códigos de **situação**: não há amostra no repositório. **A primeira tarefa prática deve ser capturar um webhook/GET de pedido real e anexá-lo à documentação.** O Lumini Hub já grava o payload cru em `webhook_events.payload`, então qualquer evento recebido na Fase 1 serve de amostra (verificar se há registros no banco de dev/VM).

---

## 5. Banco legado — FOCCO_ERP (SQL Server)

> Origem: exemplos de código do legado (apêndices) + conversa de design de 2026-07-17. **Nenhum DDL completo do legado existe no repositório**; o que segue é o que dá para reconstruir lendo código. Colunas marcadas [INFERIDO] não foram confirmadas.

### 5.1 Conexão
- Banco: **`FOCCO_ERP`**, SQL Server. Driver usado na Fase 1: `gorm.io/driver/sqlserver`.
- Variáveis que existiam (removidas em INT-002): `MSSQL_HOST` (padrão `localhost`), `MSSQL_PORT` (`1433`), `MSSQL_USER` (`sa`), `MSSQL_PASSWORD`, `MSSQL_NAME` (`FOCCO_ERP`). DSN: `sqlserver://user:pass@host:port?database=FOCCO_ERP`.
- **Regra de ouro [DECISÃO]**: **não alterar a estrutura (schema) do legado** (sem AutoMigrate, sem trigger, sem coluna nova por conta própria). Escritas só com SQL explícito e em transação. Exceção combinada: o campo de vínculo de forma de pagamento (5.7) é responsabilidade do usuário/cliente criar.

### 5.2 `NOTAS` / `NOTAS1` / `NOTAS3` — nota/pedido, itens, plano de pagamento
- **Chave composta**: `(tipentsai, nroentsai)`. `tipentsai` = tipo da nota; `nroentsai` = número (gerado por `GetSequencia("NOT")`, ver 5.4).
- Valores de `tipentsai` vistos no código [CÓDIGO]: **50** = orçamento/pedido de venda (é o tipo planejado para pedidos da LI, `staentsai='D'`); **52** = devolução de compras; **6** = devolução de entrega; devolução de vendas usa o tipo passado por parâmetro. (O comentário antigo do clone de devolução também usa `tipentsai = 02`.)
- **`NOTAS`** (cabeçalho). Colunas confirmadas nos exemplos: `tipentsai`, `nroentsai`, `staentsai` (**'D' = digitação**; 'E' aparece no código comentado como "no caixa" [INFERIDO]), `datemientsai` (emissão), `datententsai` (entrega), `codtipnot`, `codcencus` (empresa), `clientsai` (cliente), `forentsai` (fornecedor), `usuentsai`, `cfopentsai`, `nfentsai`/`serentsai` (nº/série NF), `ChaveNFeentsai`/`ChvNFCeentsai`, `tabpreentsai` (tabela de preço), `VMAIS_Funil_Etapa`, `diavalorcentsai`, `nroorigentsai`, `obsentsai`, `desiteentsai`, `munentsai`, além de dezenas de totais/impostos (`totgerentsai`, `totmerentsai`, `toticmsentsai`, `totipientsai`, `totbse*`, `tot*ent*`, `val*entsai`) e controles de retenção/crédito (`lan*`).
- **Reserva de estoque já existe na própria nota** [INFERIDO]: o clone de orçamento zera `usureservaest`, `LocArmReserva`, `transestreserva`, `transretreserva`. Isso sugere que o legado tem **mecanismo próprio de reserva** (local de reserva e transferências de reserva/retorno por nota). **Vale investigar antes de reinventar o fluxo Oficial→Reserva.**
- **`NOTAS1`** (itens): `tipentsai`, `nroentsai`, `seqiteentsai`, `codpro`, `qntentsai`, `valunientsai` (unitário), `valunitabpre`, `valtotentsai`, `desvalentsai` (desconto), `despropentsai`, `preentsai` (tabela de preço do item), `seqproproentsai` (código da promoção), `cfopiteentsai`, `codtriicmentsai`, `icmsubentsai`, e controles de movimento de estoque/pendência (`lanentpen`, `lancmvproentsai`, `movestentsai`, `qntfisestentsai`, `qntconestentsai`, `qntpeniteentsai`, `diaspeniteentsa`, `qntdeventsai`, `qntadeventsai`, `qntentpenentsai`, `qntentprodoca`, `QntRetTemp`, `qntexpdproentsa`, `seqpeniteentsai`).
- **`NOTAS3`** (plano de pagamento/parcelas): `tipentsai`, `nroentsai`, `seqplapag`, `tiptitplapag` + `titplapag` (vínculo ao título em `RECPAG0`), `diaplapag`, `tiptip` ('R' = a receber), `ctaplapag`, `lanplapag`, `seqbaiplapag`, comissões (`valcom*plapag`), cheque (`banchqplapag`, `nrochqplapag`...), boleto (`guidboletoplano`, `urlboletoplano`, `numboletoplano`, `sitboletoplano`), `cencusplapag`, etc.
- Tabelas irmãs: **`NOTAS1_3`**, **`NOTAS2`** (serviços), **`NOTAS13`** (NF referenciada: `ChvNFrefentsai`, `modNFRefEntSai` '55'/'65'), **`NOTAS15`** (carimbos), **`NOTAS19`** (acabamentos), **`PENENT`** (pendências de entrega).
- **Aviso explícito do dono [DECISÃO/CÓDIGO]**: *"é importante que não perca nenhum [campo obrigatório] porque senão pode não aparecer no sistema legado devido ao NULL"*. Os exemplos de clone e devolução **inicializam todos os campos** (zero/vazio) em vez de deixá-los NULL. **Ao inserir uma nota, nenhum campo pode ficar NULL.**

### 5.3 Como o próprio legado cria uma nota (padrão a replicar)
O `Exemplo_Clona_Orcamento.php` (apêndice B) mostra o padrão **"copiar uma nota existente"**:
1. `NovaNota = GetSequencia("NOT")`.
2. `SELECT * INTO #NOTAS/#NOTAS1/#NOTAS1_3/#NOTAS2/#NOTAS3` a partir da nota original.
3. `UPDATE` nas temporárias: novo número, `staentsai='D'`, data de emissão de hoje, usuário, e **zera** todos os campos de lançamento/imposto/status/reserva (lista completa no código).
4. Reprecifica os itens pela tabela de preço (`CADPRO2.premarven` por `codtabpre`) e zera movimentos de estoque do item.
5. `INSERT INTO notas SELECT * FROM #notas` (por posição de coluna) e demais; `DROP` das temporárias.
6. Para cada item, consulta **promoção** (`dbo.VMAIS_Preco_Promocao`, `dbo.VMAIS_Codigo_Promocao`) e, se houver, ajusta preço do item.
7. `GravaEtapa(nota, VMAIS_Funil_Etapa)` e **`CalculaNota(50, nota)`** → recalcula subtotal/desconto/total (função PHP/Scriptcase do legado, **não disponível** aqui).

O `Exemplo_Gera_Nota_Devolucao.php` (apêndice D) mostra o mesmo padrão para devolução, incluindo **aplicação de CFOP** (`AplicaCFOPVendas/Compras/Entrega`), **nota referenciada** (`NOTAS13`) e limpeza de títulos de outro cliente em `NOTAS3` via `RECPAG0`.

> **[INFERIDO] Estratégia robusta para o projeto novo**: manter no legado uma **"nota modelo" por tipo (tipentsai=50, `codtipnot` desejado)** e **cloná-la** como o ERP faz (`SELECT * INTO` → `UPDATE` → `INSERT`), sobrescrevendo só o que vem do pedido da LI. Evita o problema de campos NULL e de ordem de colunas. É sugestão minha, não decisão.

### 5.4 `CADSEQ` e `GetSequencia`
Tabela de sequências (`codseq`, `desseq`, `numseq`). Código original (PHP/Scriptcase), enviado pelo dono:

```php
function GetSequencia($CodSeq){
    $str_sql = "SELECT numseq FROM CADSEQ where codseq = upper('".$CodSeq."')";
    sc_lookup(dataset,$str_sql, "erp");
    if (empty({dataset})) {
        $Sequencia = 1 ;
        $str_sql = "INSERT INTO CADSEQ (codseq,desseq,numseq) VALUES (upper('".$CodSeq."'),'',1)";
    } else {
        $Sequencia = {dataset[0][0]}+1;
        $str_sql = "UPDATE cadseq SET numseq = '".$Sequencia."' WHERE codseq = upper('".$CodSeq."')";
    }
    sc_exec_sql($str_sql, "erp");
    return $Sequencia;
}
```
- Número da nota = `GetSequencia("NOT")`. **[DECISÃO]**: replicar em Go **dentro de transação SQL Server com `UPDLOCK`** (implementação da Fase 1 no apêndice E). **[INFERIDO] ressalva**: quando a linha ainda não existe, `UPDLOCK` não trava nada; use `WITH (UPDLOCK, HOLDLOCK)` (ou `SERIALIZABLE`) para fechar a corrida do primeiro INSERT. O legado em si **não usa lock** (lê e atualiza sem trava): **duas gravações simultâneas (legado + integração) podem colidir**; vale uma transação curta e tolerância a repetição.
- O log usa outra sequência: `PAdControl('LGS', 0, 0, &codAltera, 9)` (gera `LogAltera.codAltera`).

### 5.5 `LogAltera` — o log de alterações usado para o polling
Estrutura (print `Documentos/exemplos/CodigosExemplo/Estrutura Transaction LogAltera.png`, "Readonly"):

| Coluna | Tipo | Nulo? | Descrição |
|---|---|---|---|
| `codAltera` | Numeric(9,0) | Não (**chave**) | Código |
| `codRegAlt` | Numeric(6,0) | Sim | Código do Produto, Serviço, Cliente ou Fornecedor (**numérico**, no Go da Fase 1 foi mapeado como string) |
| `TipoAlt` | Char(1) | Não (indexado) | Tipo da alteração |
| `DatIniAlt` | DateTime | Sim | Data da alteração |
| `DatFimAlt` | DateTime | Sim | Data final |
| `CmpSpedAlt` | Char(3) | Sim | Campo alterado SPED |
| `codAntAlt` | Char(255) | Sim | Código anterior à alteração |
| `valAntAlt` | Char(255) | Sim | Valor anterior à alteração |
| `usuAlt` | Usuario | Sim | Usuário que alterou |

**Valores de `TipoAlt`** (do programa Genexus `GravaLog_Genexus.cs`, apêndice C) [CÓDIGO]:

| TipoAlt | Significado |
|---|---|
| `P` | Produto |
| `V` | Preço de venda do produto |
| `U` | Custo do produto |
| `S` | Serviço |
| `C` | Cliente |
| `F` | Fornecedor |
| `Z` | Cópia de produto |
| `Y` | "Sobre produto — alteração do parâmetro `expProConLoc` (exporta produtos via **Conector** por localidade? — empresa)" → **o legado já tem um "Conector" de exportação de produtos** [INFERIDO: vale entender o que é] |
| `E` | (sem descrição no código) |

**⚠ [INFERIDO] Problema no desenho do polling da Fase 1.** A Fase 1 usa `WHERE DatFimAlt > @cursor ORDER BY DatFimAlt`. Lendo o `GravaLog`:
- `DatFimAlt` nasce como **"ontem 23:59"** (`&dtChar = dtoc(&Today - 1) + ' 23:59'`; comentário: *"Válido até às 24h do dia anterior"*) e só é elevado ao `DatIniAlt` se este for maior. `DatIniAlt` é o **início do dia (00:00)** de algum registro anterior ou da data de cadastro do produto (`datcadpro`).
- Ou seja, **`DatFimAlt` tem granularidade de dia e não é o instante da alteração**; várias alterações no mesmo dia teriam o mesmo valor e um cursor `>` as **perderia**. Além disso, o log parece guardar o **valor anterior** (`valAntAlt`/`codAntAlt`), isto é, funciona mais como **histórico de vigência** do que como fila de eventos.
- **Sugestão**: usar **`codAltera`** (sequencial crescente) como cursor, e **conferir com dados reais** o que de fato é gravado a cada alteração de preço/produto (por exemplo: alterar um preço no legado e observar a linha criada). Isto é **a primeira validação técnica do projeto**.
- **Estoque não aparece como `TipoAlt`**. A Fase 2 do plano diz "estoque = `TipoAlt='P'`, ou o tipo que a implementação confirmar". **[ABERTO]**: descobrir como detectar mudança de estoque (saldo por local; views/funções do legado; movimentação em `NOTAS1`).

### 5.6 `CADPRO`, `CADPRO2`, preço e promoção
- **`CADPRO`**: produtos. Colunas citadas: `codpro`, `datcadpro`, `acedespro` (uso não explicado no código), **`codint`**.
- **`CADPRO.codint`** [DECISÃO]: campo de **código de referência** já usado pelo ERP; será o **vínculo com a Loja Integrada** (guarda o ID do produto na LI). Estava "ainda não informado" pela LI na sessão de design.
- **`CADPRO2`**: preço por tabela — `codpro`, `codtabpre`, **`premarven`** (preço de venda da tabela). `NOTAS.tabpreentsai` e `NOTAS1.preentsai` apontam a tabela.
- **Promoção**: funções `dbo.VMAIS_Preco_Promocao(codpro, data, loja, local, tipentsai, nroentsai)` e `dbo.VMAIS_Codigo_Promocao(...)` [CÓDIGO]. **[ABERTO]**: o preço enviado à LI considera promoção? Qual tabela de preço (`codtabpre`) representa a loja virtual (o plano diz que vem do cadastro do vendedor padrão para a nota, mas **para o catálogo** não foi definido).
- **[DECISÃO]**: sincronizar **preço de venda**, **não** o custo. Nome, descrição, categoria, imagens e variações/grade também sincronizam; o usuário confirmou que o `CADPRO` **já tem tudo estruturado** (categoria, imagens, grade) e é a fonte de verdade (as colunas/tabelas exatas não estão documentadas no repositório).

### 5.7 Formas de pagamento, vendedor, tipo de nota
- **Forma de pagamento**: não é código fixo; é cadastro. **[DECISÃO]** o de-para LI→legado vive **dentro da tabela de formas de pagamento do legado** (um campo guarda o código/nome da LI vinculado), **o middleware só lê**; é **responsabilidade do usuário/cliente garantir que o campo existe** (palavras do usuário: *"considere que existe um campo pra vincular a forma de pagamento da LI no legado, se não existir eu crio e te passo depois"*). Se a LI não tiver código, pode usar a **descrição**. Nome da tabela/coluna: **[ABERTO]** (a ser informado pelo usuário).
- **Parcelamento [DECISÃO]**: não replicar parcelas. Criar no legado uma **forma de pagamento específica "Parcelado LI"** que gera **um único título a receber** por pedido parcelado; o **financeiro dá baixa manualmente** conforme os recebimentos chegam pelo gateway da LI.
- **Vendedor padrão [DECISÃO]**: vendedor é **obrigatório** na nota do legado. Um **vendedor genérico** configurável representa os pedidos web, e o cadastro dele já carrega por padrão **centro de custo, local de armazenamento, tipo de nota (`codtipnot`) e tabela de preços** → **só o código do vendedor** vira configuração (palavras do usuário: *"só o código do vendedor genérico na configuração já resolve. Se precisar de outro depois a gente mapeia"*). Nome da tabela/colunas de vendedor: **[ABERTO]** (a Fase 2 planejava um endpoint de lookup; tabela provável "VENDEDOR"/"CADVEN", **não confirmada**).
- **`TIPNOT`** (tipo de nota): define se a nota é de venda, se emite NFe etc. Colunas vistas: `codtipnot`, `tipitetipnot`, `cfopesttipnot`, `cfopinttipnot`.

### 5.8 Locais de armazenamento e empresas
- **`LOCARM`**: `CodLocAm` (PK), `DesLocAm`, **`VMais_Local_Empresa`** (código da empresa do local → `CENCUS.codcencus`), `tipestoque` (`S`), `tiperc` (`C`). Dados da época da sessão de design: Loja 13 de Maio (1), Garantia (2), Design (4), Show Room (6), LED Express (7), Sistema Comercio (8), LED 67 (9).
- **`CENCUS`** (empresas): `codcencus`, `descencus`, `cgccencus` (CNPJ), `muncencus`. Dados: 1 CONSOLIDADO; 2 SISTEMA COMERCIO (47719201000107); 4 LED 67 LTDA (21091549000109); 5 LED EXPRESS (10171964000156).
- Outras tabelas vistas: `EMPRESA` (`codemp`, `diavalidorc`), `CFOPS` (`codcfop`, `codcfopdev`, `CodCfopDev2`), `CADMUN` (`muncod`, `munest`), `RECPAG0` (títulos: `tiptit`, `seqtit`, `codclitit`).

### 5.9 Fluxo de estoque numa venda web [DECISÃO]
```
OFICIAL ──(venda web fechada: transferência)──► RESERVA ──(financeiro fatura)──► sai de vez / enviado ao cliente
   ▲                                               │
   └────────────(pedido cancelado: devolve)────────┘
```
- Dois locais: **Oficial** (de onde sai) e **Reserva** (provisório). `codlocarm_oficial` passa a vir do vendedor padrão; **`codlocarm_reserva` continua configuração própria** ("talvez a gente precise só manter o local para reserva").
- Conflito físico × web (alguém põe na sacola enquanto a loja física vende): o usuário acha que "vale quem fechar primeiro", mas **vai confirmar com a diretoria** → **[ABERTO]**.

---

## 6. Regras de negócio da Fase 2 (decididas)

### 6.1 Reação por status do pedido [DECISÃO]

| Status LI | Ação |
|---|---|
| **Criado** | Cria a **nota de venda** no legado (`NOTAS`/`NOTAS1`/`NOTAS3`) e **reserva** estoque Oficial → Reserva. |
| **Pago** | Marca como **pré-venda pendente de faturamento no Caixa** — **o mesmo mecanismo/fila** de uma venda de loja física deixada sem faturar (não é status separado). **Sem** faturamento automático, **sem** movimentação extra de estoque. (*"a princípio vamos deixar no caixa"*) |
| **Cancelado** | **Devolve** a quantidade reservada ao estoque Oficial. |
| **Enviado / Entregue** | **Só log**. Nenhuma ação no legado (a saída real acontece no faturamento manual). |
| **Devolvido** | **Só log**. Devolução física/fiscal é **manual** pelos operadores da loja. |

**[ABERTO]**: regra de **emissão de nota fiscal e despacho** a partir da pré-venda do pedido pago; o usuário precisa alinhar com o cliente. O Épico previa apenas "marcar como pendente", não a automação seguinte.

### 6.2 Sincronismo de produtos (legado → LI) [DECISÃO]

| Dado | Sincroniza? | Observação |
|---|---|---|
| Preço de **venda** (`TipoAlt='V'`) | Sim | `/produto_preco` |
| **Custo** (`TipoAlt='U'`) | Não | interno |
| Nome, descrição | Sim | `/produto` |
| Categoria | Sim | `/produto` ou `/categoria` (confirmar) |
| Imagens | Sim | endpoint a confirmar |
| Variações/grade | Sim | `/grade` (confirmar) |
| **Estoque** | Sim, **valor pendente** | ver 13; depende da política físico × virtual |

- **Produto novo** [DECISÃO]: o middleware cria na LI via `POST /produto` e **grava o `codint` retornado em `CADPRO.codint`**. Como detectar "produto sem `codint`" fica para a implementação (cruzar evento `LogAltera` tipo `P` com `codint` vazio, **ou** varredura periódica `CADPRO WHERE codint IS NULL`).
- **Frequência** [DECISÃO]: o usuário pediu "tempo real"; **trigger no legado foi descartado** (viola a regra de não mexer no schema). Fica **polling**, com intervalo **configurável** em Configurações → Integrações (`PollingIntervalSeconds`, **padrão 60 s**).
- **Erro** [DECISÃO]: **retry automático** na próxima rodada de polling; falha persistente vira **log visível** na tela de Integrações (reaproveitando `SyncLog`).

---

## 7. Modelo de configuração

### 7.1 Hoje no Lumini Hub (Fase 1) — tabela `integration_configs` (chave/valor)

| Chave | Descrição |
|---|---|
| `li_api_key` | Chave de API da LI |
| `li_app_key` | Chave de Aplicação |
| `li_webhook_secret` | Segredo do webhook |
| `codtipnot` | Tipo de nota dos pedidos da LI |
| `codlocarm_oficial` | Local oficial |
| `codlocarm_reserva` | Local de reserva |
| `codemp` | Empresa vinculada à LI |

### 7.2 Alvo da Fase 2 [DECISÃO]

| Campo | Mudança |
|---|---|
| `LiPersonalToken` | renomeia `LiApiKey` |
| `LiAppKey` | **removido** |
| `LiPersonalTokenIssuedAt` | **novo** (aviso de expiração: 15 dias antes dos 90) |
| `LiWebhookSecret` | mantido (header ou query string, a confirmar) |
| `CodVendedorPadrao` | **novo**: resolve tipo de nota, centro de custo e tabela de preços (e local oficial) |
| `CodTipNot` | **removido** (vem do vendedor) |
| `CodLocArmOficial` | **removido** (vem do vendedor) |
| `CodLocArmReserva` | mantido |
| `CodEmp` | mantido |
| `PollingIntervalSeconds` | **novo**, padrão 60 |

> Nota histórica: `codtipnot` chegou a ser tratado como "pendência de decisão do cliente"; foi **corrigido em 2026-09-27** — é só configuração (e agora resolvido pelo vendedor padrão).

---

## 8. O que já existe no Lumini Hub (Fase 1) e pode ser reaproveitado

### 8.1 Visão
Microsserviço Go **`api.integrations`**, porta **4007**, em `Backend/microservices/api.integrations/`. Acessado pelo **gateway** (`/api/integrations/*`, porta 4000; o CORS é só do gateway). Persistência no **Postgres** (compartilhado fisicamente, sem joins entre serviços). Roda com `go run main.go`; no deploy (`deploy/docker-compose.prod.yml`) fica no **profile `integrations`, desligado por padrão**. Frontend: Configurações → Integrações (`Frontend/src/pages/settings/IntegrationsPage.tsx`, `components/integrations/*`, `services/integrations/*`, `types/integration.ts`, `schemas/integration-settings-schema.ts`).

### 8.2 Tabelas (Postgres)
- **`integration_configs`** (`Key` único, `Value`, `Description`) — ver 7.1; `ConfigService` mantém cache em memória (`Reload/Get/SeedDefaults/UpdateSettings`).
- **`sync_logs`**: `Direction` (`li_to_sql`/`sql_to_li`), `EntityType`, `ReferenceID`, `Status` (`success`/`error`/`pending`), `Message` (500), `Details` (JSONB).
- **`product_mappings`**: `CodPro` (único), `LiProductID`, `LiSku`, `LastSyncedAt`, `SyncStatus` — espelho/cache do `CADPRO.codint`.
- **`webhook_events`**: `Source`, `EventType`, `Headers` (JSONB), `Payload` (JSONB), `Status` (`received`/`processed`/`error`), `ReceivedAt`, `ProcessedAt`, `ErrorMessage` (500).

### 8.3 Rotas
| Método | Rota | Permissão | Função |
|---|---|---|---|
| GET | `/api/integrations/settings` | `integrations.view` | configurações |
| PUT | `/api/integrations/settings` | `integrations.edit` | upsert em lote (campos `nil` ignorados) |
| POST | `/api/integrations/sync-logs/filter` | `integrations.view` | busca paginada (`direction`, `entity_type`, `status`, `page_no`, `page_size`, `order_by_column`, `is_asc`) |
| POST | `/api/integrations/webhook-events/filter` | `integrations.view` | idem para `webhook_events` |
| POST | `/api/integrations/webhooks/loja-integrada` | **público** (valida `X-Webhook-Secret`) | grava o payload cru como `WebhookEvent` `received` |

- ⚠ O receptor só valida o segredo **se ele estiver configurado**; com segredo vazio **aceita qualquer requisição**. Endurecer.
- As escritas são **auditadas** pelo `LoggerMiddleware` (tabela `system_logs`); **webhooks ficam fora** da auditoria.
- Padrões do projeto: respostas por `utils.SuccessResponse/ErrorResponse`, busca por `POST .../filter`, Repository + Unit of Work (no Postgres), RBAC por permissão.

### 8.4 O que a Fase 1 **não** faz
Não processa o `WebhookEvent` (só persiste), não tem cliente HTTP da LI, não tem scheduler, não tem domínio de `NOTAS`, e **não fala mais com o SQL Server** (removido em INT-002).

### 8.5 Onde recuperar o código removido
```bash
git show 52e0f37^:Backend/microservices/api.integrations/internal/legacy/domain/log_altera.go
git show 52e0f37^:Backend/microservices/api.integrations/internal/legacy/repository/sequence_repository.go
git show 52e0f37 --stat   # lista de tudo que saiu no INT-002
```
Os arquivos principais estão no **apêndice E**.

### 8.6 Empresas/lojas do cliente
Ver 5.8. O vínculo da LI a uma empresa é `codemp` (configuração).

---

## 9. Backlog planejado para a Fase 2 (EPIC INT-1) — para adaptar ao projeto novo

Decomposto em 2026-09-27 (pausado). Mantido aqui como **sugestão de ordem de trabalho**; no projeto novo as camadas de "Postgres do Lumini Hub" podem mudar.

| PBI | Conteúdo |
|---|---|
| **INT-1.1** Reformular configuração e tela | `IntegrationConfig` (7.2); expiração do token (`li_personal_token_expires_at` / `..._expiring_soon`); lookup de **vendedores do legado** (select de `CodVendedorPadrao`); tela atualizada |
| **INT-1.2** Cliente HTTP da LI | base com Personal Token (**sem retry embutido**); produto/preço (`/produto`, `/produto_preco`; `/produto_estoque` escrito mas **não usado** até a decisão de estoque); pedido (`/pedido`) |
| **INT-1.3** Domínio legado + criação de nota | structs `NOTAS/NOTAS1/NOTAS3` (sem ORM de migração); `GetSequencia` com `UPDLOCK`; **leitura** do de-para de pagamento (pré-condição: campo existir no legado); serviço que monta nota/itens/pagamento (inclui "Parcelado LI") |
| **INT-1.4** Webhook de Pedido por status | segredo (header **e** query string); Criado (nota + reserva); Pago (pré-venda pendente no Caixa); Cancelado (devolve); Enviado/Entregue/Devolvido (só log) |
| **INT-1.5** Produtos legado → LI | esqueleto do scheduler (cursor, `PollingIntervalSeconds`, `SyncLog`); nome/descrição/categoria + **criação de produto novo com `codint`**; preço de venda; imagens/variações; retry + log; **estoque BLOQUEADO** até a decisão |

Dependências principais: **INT-1.1.1 (configuração) destrava quase tudo** (token → cliente HTTP; vendedor padrão → nota; intervalo → scheduler).

---

## 10. Riscos e armadilhas já identificados

1. **Campos NULL na nota** fazem a nota "sumir" no ERP (aviso do dono). Inicializar tudo, ou **clonar uma nota modelo** (5.3).
2. **Totais e impostos**: o ERP chama `CalculaNota(...)`, `GravaEtapa(...)`, `AplicaCFOP*` **depois** de inserir. Um serviço externo que só faz `INSERT` deixa a nota **sem totais/CFOP corretos** [ABERTO — decisão crítica: replicar o cálculo, chamar procedimento do legado, ou deixar a nota em "digitação" e o operador completa].
3. **Cursor do `LogAltera`** com granularidade de dia (5.5).
4. **Estoque** não vem do `LogAltera` (5.5).
5. **Corrida de sequência** em `CADSEQ` (5.4) e concorrência com o ERP em uso.
6. **Idempotência**: webhooks podem chegar repetidos; usar o **número do pedido da LI** como chave para nunca criar duas notas do mesmo pedido.
7. **Expiração silenciosa do token** (a cada 90 dias, renovado só pelo dono).
8. **Rate limit** da LI e carga no SQL Server do cliente (polling curto).
9. **Webhook receptor sem segredo** aceita qualquer requisição; sem sandbox da LI.
10. **Exposição de rede**: a LI precisa alcançar uma **URL pública** para webhook; o servidor do legado pode não ter (ver 11).
11. **Dono do ERP legado** não autorizou integração no sistema web novo; manter a integração **fora** do ERP e **sem alterar o schema** (exceção combinada: campo de vínculo de pagamento).

---

## 11. Considerações para o projeto separado (**sugestões minhas**, não decisões)

- **Onde roda**: no servidor do legado, perto do SQL Server (decisão de 2026-10-01). Isso favorece **conexões só de saída** (o middleware chama a LI e o banco local).
- **Receber pedidos sem URL pública**: duas saídas: (a) o receptor de webhook continua **na nuvem** (o `api.integrations` do Lumini Hub já faz e persiste em `webhook_events`) e o app local **busca os eventos pendentes** por chamada de saída; (b) o app local faz **polling de `GET /pedido`** da LI e dispensa webhook (sem problema do segredo de header). A (b) é a mais simples de operar; trocar depois por webhook é possível.
- **Estados de processamento**: guardar por pedido da LI o status do processamento (recebido → nota criada → reservado → ...), para retomar após queda e garantir idempotência. O `WebhookEvent`/`SyncLog` do Lumini Hub é um bom modelo.
- **Persistência própria leve** (SQLite/Postgres) para config, logs e mapeamentos, **sem tocar o schema do legado**.
- **Observabilidade**: tela/arquivo de log de erros, alerta de **token perto de expirar** e de **falhas repetidas** (já decidido: log visível + aviso de 15 dias).
- **Segurança**: token e senha do SQL Server fora do código; usuário SQL com **permissões mínimas** (apenas as tabelas necessárias); segredo no webhook.
- **Ordem sugerida de validação** (reduz risco antes de escrever código de negócio): (1) gerar token com o dono e testar a autenticação; (2) capturar um **pedido/webhook real**; (3) alterar um preço no legado e ver **o que o `LogAltera` grava**; (4) criar manualmente uma nota tipo 50 via ERP e **comparar** com o que o serviço insere; (5) só então codificar.

---

## 12. Referências no repositório Lumini Hub

| O quê | Onde |
|---|---|
| Plano da Fase 2 (escopo completo, com fontes) | `Documentos/Planejamento/Modulo_9_Integracoes/plano_integrations.md` |
| Backlog INT-1 (28 tarefas) e Fase 1 | `Documentos/Planejamento/Modulo_9_Integracoes/tasks_integrations.md` |
| Conversa de design original (schema, locais, CENCUS, `GetSequencia`) | `Documentos/Diversos/Lumini Hub Project Initiation.md` |
| Exemplos de código do legado | `Documentos/exemplos/CodigosExemplo/` (`Exemplo_Clona_Orcamento.php`, `Exemplo_Gera_Nota_Devolucao.php`, `GravaLog_Genexus.cs`, `Estrutura Transaction LogAltera.png`) |
| Código da Fase 1 | `Backend/microservices/api.integrations/` |
| Frontend de Integrações | `Frontend/src/{pages/settings/IntegrationsPage.tsx, components/integrations/, services/integrations/, types/integration.ts, schemas/integration-settings-schema.ts}` |
| Logs de sessão | `Documentos/Planejamento/Historico/log_2026-07-17.md`, `log_2026-09-27.md` |
| Itens do BACKLOG | `Documentos/Planejamento/BACKLOG.md` (**INT-001** pausado, **INT-002** concluído) |
| Plano geral para os sócios | `Documentos/Diversos/plano_geral_socios.md` |

**Fontes externas**: [Ajuda LI — chaves e personal token](https://ajuda.lojaintegrada.com.br/pt-BR/articles/931152-como-gerar-chaves-de-api-e-o-personal-token-chave-de-aplicacao-da-minha-loja) · [Ajuda LI — Chave de Aplicação](https://ajuda.lojaintegrada.com.br/pt-BR/articles/5360466-como-obter-a-chave-de-aplicacao-para-integrar-com-a-loja-integrada) · [Ajuda LI — como utilizar a API](https://ajuda.lojaintegrada.com.br/pt-BR/articles/12500189-como-utilizar-a-api-da-loja-integrada-para-automacoes-e-integracoes) · [Ajuda LI — webhook](https://ajuda.lojaintegrada.com.br/pt-BR/articles/9655071-como-configurar-webhook) · [Documentação oficial da API (JS)](https://api-docs.lojaintegrada.com.br/) · [LinkAPI — endpoints](https://developers.linkapi.solutions/docs/lojaintegrada) · [Blueprint v1 (descontinuado)](https://jsapi.apiary.io/apis/lojaintegrada.apib) · [Comunidade LI — sandbox](https://comunidade.lojaintegrada.com.br/t/sandbox-para-desenvolvimento-de-integracao-via-api/52714) · [AnythingMCP — conector LI](https://anythingmcp.com/guides/loja-integrada-to-mcp). Contato do programa de integradores: `integrador@lojaintegrada.com.br`.

---

## 13. Pendências e perguntas em aberto (consolidado)

**Decisões de negócio (cliente/diretoria):**
1. **Prioridade de estoque físico × virtual** quando os dois vendem a última unidade (o usuário inclina a "quem fechar primeiro", **a confirmar**) e **qual valor de estoque** enviar à LI (saldo Oficial cru × com "colchão de segurança").
2. **Emissão de nota fiscal e despacho** a partir da pré-venda do pedido pago.

**Confirmações práticas (usuário):**
3. **Header do Personal Token** e se ele permite **registrar webhook** (e se aceita header customizado × query string para o segredo).
4. Nome da **tabela/colunas** de formas de pagamento no legado e **criar o campo de vínculo** com a LI (+ cadastrar "Parcelado LI").
5. Nome da **tabela/colunas de vendedor** e **criar/escolher o vendedor genérico** e o `codint`/código dele.
6. Qual **tabela de preço** (`codtabpre`) e se **promoção** entram no preço enviado à LI.

**Técnicos (a investigar no legado):**
7. O que o **`LogAltera`** realmente grava por alteração (cursor por `codAltera`?); como detectar **mudança de estoque**.
8. **Totais/impostos/CFOP** da nota criada fora do ERP (replicar `CalculaNota`/`AplicaCFOP`?); comparar com nota real tipo 50.
9. Existe **mecanismo de reserva de estoque** na própria nota (`LocArmReserva`, `transestreserva`, `transretreserva`)? Usar em vez de transferência manual?
10. O **"Conector"** de exportação de produtos do legado (`TipoAlt='Y'`, `expProConLoc`) — o que é e se há sobreposição.
11. Colunas de **categoria, imagens e variações** no `CADPRO` e endpoints equivalentes na LI.
12. **Payload real** do webhook/pedido da LI e **códigos de situação** (anexar amostra).
13. **Cliente do pedido (lacuna do planejamento, identificada em 2026-11-13)**: a nota do legado exige o cliente (`NOTAS.clientsai`), mas **nenhum documento do projeto define como achar ou cadastrar o cliente do pedido da LI** no legado (busca por CPF/CNPJ? cadastro novo? cliente genérico "consumidor web"?). Também não estão definidos **endereço de entrega** e **frete** (`valfreentsai`) na nota. Precisa de decisão do usuário e de mapeamento da tabela de clientes do legado (o código Genexus cita `codcli`/`datcadcli`).
14. **Outras integrações já ativas na loja [INFERIDO, a partir do painel da LI em 2026-11-13]**: a tela *Chaves para acesso à API* lista chaves de **Integrando.se**, **Fidelizar** e **Bling (2 chaves)**. Se algum deles já sincroniza pedidos, produtos ou estoque com a LI, a nova integração pode **duplicar pedidos** ou **brigar por preço/estoque**. Verificar o que cada um faz antes de ligar qualquer escrita na LI.
15. **Estado atual das credenciais (2026-11-13)**: só é possível cadastrar uma nova **Chave de API**; o botão **Personal Token** está desabilitado ("Apenas o proprietário pode gerar um personal token"). As chaves de API têm 20 caracteres hexadecimais. Sem App Key e sem Personal Token ainda não há como autenticar; o desenvolvimento precisa de um **LI simulado** até o token chegar.

---

## Apêndice A — Conversa de design original (trechos-chave do usuário)

Fonte completa: `Documentos/Diversos/Lumini Hub Project Initiation.md`. Declarações do usuário que fundamentam o desenho:

- *"O cliente para o qual estou desenvolvendo esse novo ERP usa um ERP que é parte desktop e parte web, com banco SQL Server. [...] o dono do sistema não autorizou fazer a integração direto no sistema web novo por motivos dele. [...] vamos criar um serviço que inicialmente vai fazer a integração com a Loja Integrada e conversar com o banco SQL Server, mas quando terminar o novo sistema vamos virar ele pra usar somente o novo sistema."*
- *"Esse microsserviço vai fazer a sincronização de pedidos feitos pela loja virtual, gerando pedidos de venda dentro do banco SQL Server, e vai manter os dados dos produtos na loja integrada atualizados: estoque, descrição, etc."*
- Sobre atualização: *"tempo real"*; estratégia combinada: **polling rápido varrendo a tabela de log de alterações** do SQL Server.
- Campos mínimos da nota: *"pode ver nos códigos de exemplo [...] o clone [...] inicia os campos obrigatórios zerados. [...] é importante que não perca nenhum, senão pode não aparecer no sistema legado devido ao Null."*
- Vínculo de produto: *"no ERP usamos o campo `codint`, um campo para código de referência."*
- Tipo de nota: *"`codtipnot`. Esse tipo de notas define se a nota é de vendas, se emite ou não NFe, e outras configurações."*
- Estoque: *"após a venda na web ser fechada o estoque vai sair do oficial e ser enviado para o local reserva até o financeiro faturar a venda, quando o produto vai de fato deixar o estoque oficial e ser enviado pro cliente."*
- Prioridade: *"acho que vale quem fechar primeiro, mas vou confirmar com a diretoria."*

**Resumo do `GetSequencia`**: ver 5.4. **Estrutura `LOCARM`/`CENCUS`**: ver 5.8.

---

*Os apêndices B–E trazem o código-fonte original, copiado sem alterações.*

---

## Apêndice B — `Exemplo_Clona_Orcamento.php` (clona uma nota de venda, tipentsai=50)

Origem: `Documentos/exemplos/CodigosExemplo/Exemplo_Clona_Orcamento.php`. Scriptcase/PHP. Mostra o padrão de criação de nota e a lista dos campos que precisam ser inicializados.

```php
<?php

function ClonarOrcamento() {
    //

    if( !ValidarDados() ) 
    { 
        
        $nroentsai = [clone_nroentsai] ; //Orçamento Original

        sc_lookup(tabelaset, "Select N.tabpreentsai, N.VMAIS_Funil_Etapa, T.tipitetipnot From NOTAS N INNER JOIN TIPNOT T ON N.codtipnot = T.codtipnot Where N.nroentsai = $nroentsai");

        $tabpreentsai = {tabelaset[0][0]} ;
        $VMAIS_Funil_Etapa = {tabelaset[0][1]} == null ? 0 : {tabelaset[0][1]};
        $tipoEmisNF = {tabelaset[0][2]} == null ? 0 : {tabelaset[0][2]};

        $datemientsai = date('Y-m-d');

        $NovaNota = GetSequencia("NOT");

        $SQL = "
        SELECT * INTO #NOTAS
        FROM NOTAS where notas.nroentsai = $nroentsai

        SELECT * INTO #NOTAS1
        FROM NOTAS1 where NOTAS1.nroentsai = $nroentsai

        SELECT * INTO #NOTAS1_3
        FROM NOTAS1_3 where NOTAS1_3.nroentsai = $nroentsai

        SELECT * INTO #NOTAS2
        FROM NOTAS2 where notas2.nroentsai = $nroentsai

        SELECT * INTO #NOTAS3
        FROM NOTAS3 where notas3.nroentsai = $nroentsai

        UPDATE #NOTAS SET nroentsai = $NovaNota, staentsai = 'D',datemientsai = convert(date,getdate()), datententsai = null, diavalorcentsai = (select diavalidorc from empresa where codemp=1)

        update #notas set 
            lanpisretentsai = 0
            ,lanissretentsai = 0
            ,lanirrfretentsa = 0
            ,laninssretentsa = 0
            ,lancrepisentsai = 0
            ,lancreipientsai = 0
            ,lancrecofentsai = 0
            ,lancreicmentsai = 0
            ,lanipiretentsai = 0
            ,lanpisorgpubent = 0
            ,lanirrorgpubent = 0
            ,lancslorgpubent = 0
            ,lancoforgpubent = 0
            ,modalanpentsai = 0
            ,lancofretentsai = 0
            ,lancslretentsai = 0
            ,lancrecslentsai = 0
            ,lancreissentsai = 0
            ,nforientsai = 0
            ,ChvNFCeentsai = ''
            ,ChaveNFeentsai = ''
            ,nfentsai = 0
            ,usuentsai = '".[usr_login]."'
            ,usulibdespro = ''
            ,usulibven = ''
            ,usucanentsai = ''
            ,usuatufinentsai = ''
            ,datatufinentsai = null
            ,usuentbonentsai = ''
            ,datentbonentsai = null
            ,usureservaest = ''
            ,LocArmReserva = 0
            ,transestreserva = 0
            ,transretreserva = 0
            ,stabonentsai = ''
            ,stafinentsai = ''

        UPDATE #NOTAS1 set preentsai = $tabpreentsai, seqproproentsai = 0 where preentsai = 0

        UPDATE #NOTAS1 SET  
            nroentsai = $NovaNota, 
            desvalentsai = 0, 
            valunientsai = CADPRO2.premarven, 
            valunitabpre = CADPRO2.premarven, 
            valtotentsai = round(qntentsai * CADPRO2.premarven,2) 
        FROM #NOTAS1 
            LEFT OUTER JOIN CADPRO2 ON #NOTAS1.codpro = CADPRO2.codpro AND #NOTAS1.preentsai = CADPRO2.codtabpre

        update #NOTAS1 SET  
            lanentpen = 0
            ,lancmvproentsai = 0
            ,movestentsai 	 = 0
            ,qntfisestentsai = 0
            ,qntconestentsai = 0
            ,qntpeniteentsai = 0
            ,diaspeniteentsa = 0
            ,qntdeventsai 	 = 0
            ,qntadeventsai 	 = 0
            ,qntentpenentsai = 0
            ,qntentprodoca 	 = 0
            ,QntRetTemp 	 = 0
            ,qntexpdproentsa = 0
            ,seqpeniteentsai = 0


        update #notas1_3 set nroentsai = $NovaNota
        update #notas2 set nroentsai = $NovaNota
        update #notas3 set nroentsai = $NovaNota

        update #notas3 set
            lanplapag = 0
            ,nrolanfrecxa = 0
            ,lantarplapag = 0
            ,lanbaicreterc = 0

        INSERT INTO notas
        SELECT * FROM #notas
        WHERE #notas.nroentsai = $NovaNota

        INSERT INTO notas1
        SELECT * FROM #notas1
        WHERE #notas1.nroentsai = $NovaNota

        INSERT INTO notas1_3
        SELECT * FROM #notas1_3
        WHERE #notas1_3.nroentsai = $NovaNota

        INSERT INTO notas2
        SELECT * FROM #notas2
        WHERE #notas2.nroentsai = $NovaNota

        INSERT INTO notas3
        SELECT * FROM #notas3
        WHERE #notas3.nroentsai = $NovaNota

        drop table #NOTAS
        drop table #NOTAS1
        drop table #NOTAS1_3
        drop table #NOTAS2
        drop table #NOTAS3" ;

        sc_exec_sql($SQL);

        // Verifica se tem itens em promoção 

        sc_lookup(itemset,'select tipentsai, nroentsai, seqiteentsai, notas1.codpro, cadpro.acedespro, desvalentsai ,despropentsai from notas1 inner join cadpro on notas1.codpro = cadpro.codpro where tipentsai = 50 and nroentsai = '.$NovaNota) ;

        foreach({itemset} as $key=>$step) {

            sc_lookup(promoset,"Select dbo.VMAIS_Preco_Promocao($step[3], CONVERT(datetime, '".substr($datemientsai,0,10)."',102), [usr_loja], [usr_local], 50, $NovaNota) AS Preco_Promo, dbo.VMAIS_Codigo_Promocao($step[3], CONVERT(datetime, '".substr($datemientsai,0,10)."', 102), [usr_loja], [usr_local], 50, $NovaNota) AS Codigo_Promo");

            if (!empty({promoset}))
            {
                if ({promoset[0][0]} > 0)
                {
                    $update = '
                    update notas1 set 
                        preentsai = 0,
                        seqproproentsai = '.{promoset[0][1]}.',
                        valunitabpre = '.{promoset[0][0]}.',
                        valunientsai = '.{promoset[0][0]}.',
                        desvalentsai = 0,
                        despropentsai = 0,
                        valtotentsai = round(qntentsai * '.{promoset[0][0]}.',2)
                    where 
                        tipentsai = 50 and
                        nroentsai = '.$NovaNota.' and
                        seqiteentsai = '.$step[2] ;

                    sc_exec_sql($update) ;
                }
            }
        }

        sc_exec_sql('update notas set desiteentsai = 0 where tipentsai = 50 and nroentsai = '.$NovaNota) ;

        GravaEtapa($NovaNota, $VMAIS_Funil_Etapa );

        list ($SubTotal, $Desconto, $Total) = CalculaNota(50,$NovaNota) ;

        if($tipoEmisNF != 2) { //MAN-3951
            sc_redir("Control_Orcamento_Edicao.php",glo_tipentsai=50;glo_nroentsai=$NovaNota);
        }
        else
        {
            sc_redir('Form_Orcamento_Servico',tipentsai=50;nroentsai=$NovaNota);
        }

    } else {
        sc_exit(c);
    }

}
```

---

## Apêndice C — `GravaLog_Genexus.cs` (como o legado grava o `LogAltera`)

Origem: `Documentos/exemplos/CodigosExemplo/GravaLog_Genexus.cs` (é código **Genexus**, a extensão `.cs` é só do arquivo de exemplo).

```
Call(PRegLogDep, &Pgmname, &Pgmdesc) // *** Log para Depuração ***

if &codRegAlt > 0
    &dtChar = dtoc(&Today - 1) + ' 23:59' // Válido até às 24h do dia anterior
    &DatFimAlt = ctot(&dtChar)
    &DatIniAlt = nullvalue(&DatIniAlt)
    
    for each (DatFimAlt) 
        where codRegAlt = &codRegAlt
        where TipoAlt = &TipoAlt
            &dtChar = str(DatFimAlt.Day(),2) + '/' + str(DatFimAlt.Month(),2) + '/' + str(DatFimAlt.Year(),4) + ' 00:00'
            &DatIniAlt = ctot(&dtChar)
            exit
        when none
            do case
                case &TipoAlt = 'P' // Produtos
                    for each codpro
                        where codpro = &codRegAlt
                            &dtChar = str(datcadpro.Day(),2) + '/' + str(datcadpro.Month(),2) + '/' + str(datcadpro.Year(),4) + ' 00:00'
                            &DatIniAlt = ctot(&dtChar)
                    endfor
                case &TipoAlt = 'S' // Serviços
                    for each codser
                        where codser = &codRegAlt
                            &dtChar = str(dtCadSer.Day(),2) + '/' + str(dtCadSer.Month(),2)   + '/' + str(dtCadSer.Year(),4)  + ' 00:00'
                            &DatIniAlt = ctot(&dtChar)
                    endfor
                case &TipoAlt = 'C' // Clientes
                    for each codcli
                        where codcli = &codRegAlt
                            &dtChar = str(datcadcli.Day(),2) + '/' + str(datcadcli.Month(),2) + '/' + str(datcadcli.Year(),4) + ' 00:00'
                            &DatIniAlt = ctot(&dtChar)
                    endfor
                case &TipoAlt = 'F' // Fornecedores
                    for each codfor
                        where codfor = &codRegAlt
                            &dtChar = str(datcadfor.Day(),2) + '/' + str(datcadfor.Month(),2) + '/' + str(datcadfor.Year(),4) + ' 00:00'
                            &DatIniAlt = ctot(&dtChar)
                    endfor
                 case &TipoAlt = 'U' // Custo de Produto
                    for each codpro
                        where codpro = &codRegAlt
                            &dtChar = str(datcadpro.Day(),2) + '/' + str(datcadpro.Month(),2) + '/' + str(datcadpro.Year(),4) + ' 00:00'
                            &DatIniAlt = ctot(&dtChar)
                    endfor
                  case &TipoAlt = 'V' // Preço de Venda do Produto
                    for each codpro
                        where codpro = &codRegAlt
                            &dtChar = str(datcadpro.Day(),2) + '/' + str(datcadpro.Month(),2) + '/' + str(datcadpro.Year(),4) + ' 00:00'
                            &DatIniAlt = ctot(&dtChar)
                    endfor

                  case &TipoAlt = 'Y' // // Sobre produto - Alteração parametro expProConLoc - Exporta Produtos via Conector por Localidade? - Empresa 
                         &DatIniAlt = now()
                    

                  case &TipoAlt = 'Z' // Cópia de Produtos
                    for each codpro
                        where codpro = &codRegAlt
                            &dtChar = str(datcadpro.Day(),2) + '/' + str(datcadpro.Month(),2) + '/' + str(datcadpro.Year(),4) + ' 00:00'
                            &DatIniAlt = ctot(&dtChar)
                    endfor

                case &TipoAlt = 'E'
                    &DatIniAlt = now()
            endcase
    endfor
    
    if &DatFimAlt < &DatIniAlt
        &DatFimAlt = &DatIniAlt
    endif
    
    call(PAdControl ,'LGS' ,0 ,0 ,&codAltera ,9 )
    new
        codAltera   = &codAltera
        TipoAlt    = &TipoAlt
        codRegAlt  = &codRegAlt
        codAntAlt  = &codAntAlt
        CmpSpedAlt = &CmpSpedAlt
        DatIniAlt  = &DatIniAlt
        DatFimAlt  = &DatFimAlt
        valAntAlt  = &valAntAlt
        usuAlt     = &Usuario
    endnew
  
    PDaCommit.Call()

endif

```

---

## Apêndice D — `Exemplo_Gera_Nota_Devolucao.php` (trechos: devolução de vendas, CFOP e nota referenciada)

Origem: `Documentos/exemplos/CodigosExemplo/Exemplo_Gera_Nota_Devolucao.php` (arquivo completo, ~40 KB, no repositório). Aqui só as partes úteis para criar/derivar notas: **`CriaDevolucao` + `GeraDevVendas`** (linhas 1–94), **`AplicaCFOPVendas`** (230–279) e **`InsereNotaRef`** (372–397). O arquivo também traz `GeraDevCompras`, `GeraDevEntrega` (com `NOTAS2/15/19`), `AplicaCFOPCompras/Entrega` e uma versão antiga comentada.

```php
<?php
	function CriaDevolucao($nro_origem, $tip_origem, $tip_nfdev) {
		$nroentsai_ori = (int)$nro_origem;
		$tipentsai_ori = (int)$tip_origem;
		$v_tip_nfdev   = (int)$tip_nfdev;

		// Captura uma nova sequência oficial do ERP
		$NovaNota = GetSequencia("NOT");

		if (empty($NovaNota) || $NovaNota == 0) {
			return 0;
		}

		// ROTEAMENTO LOGÍCO: Chamada direta sem "$this->" para compatibilidade com o Scriptcase
		if ($v_tip_nfdev == 52) {
			return GeraDevCompras($nroentsai_ori, $tipentsai_ori, $NovaNota);
		} elseif ($v_tip_nfdev == 6) {
			return GeraDevEntrega($nroentsai_ori, $tipentsai_ori, $NovaNota);
		} else {
			return GeraDevVendas($nroentsai_ori, $tipentsai_ori, $NovaNota, $v_tip_nfdev);
		}
	}

	function GeraDevVendas($nroentsai, $tipentsai_ori, $NovaNota, $tipentsai) {
		$v_nroentsai = (int)$nroentsai;
		$v_novanota = (int)$NovaNota;
		$v_tipentsai = (int)$tipentsai;
		$v_orig_tipentsai = (int)$tipentsai_ori;

		$v_usr_login = isset([usr_login]) ? trim([usr_login]) : 'usr';
		$Tabela0 = '#NOTAS_' . $v_usr_login;
		$Tabela1 = '#NOTAS1_' . $v_usr_login;
		$Tabela3 = '#NOTAS3_' . $v_usr_login;

		$where_orig = ($v_orig_tipentsai > 0) 
			? " WHERE tipentsai = " . $v_orig_tipentsai . " AND nroentsai = " . $v_nroentsai
			: " WHERE nroentsai = " . $v_nroentsai;

		$where_orig_n3 = ($v_orig_tipentsai > 0)
			? " WHERE tipentsai = " . $v_orig_tipentsai . " AND nroentsai = " . $v_nroentsai . " AND titplapag > 0"
			: " WHERE nroentsai = " . $v_nroentsai . " AND titplapag > 0";

		// 1. Cabeçalho da Nota (Copia e inicializa campos legados)
		$SQL = "SELECT * INTO $Tabela0 FROM NOTAS WITH (nolock) " . $where_orig . "; ";
		$SQL .= "UPDATE $Tabela0 SET tipentsai = $v_tipentsai, nroentsai = $v_novanota, staentsai = 'D', datemientsai = CONVERT(DATE, GETDATE()), datententsai = CONVERT(DATE, GETDATE()), usuentsai = " . sc_sql_injection($v_usr_login) . ", nroorigentsai = $v_nroentsai, tipdeventsai = '', nforientsai = nfentsai, sernforientsai = serentsai, nfentsai = 0, codtipnot = 0, serentsai = '', obsentsai = 'DEVOLUCAO DE VENDA REFERENTE A DOC NRO.' + LTRIM(STR(nfentsai)) + ' SERIE ' + LTRIM(serentsai), totgerentsai = 0, totmerentsai = 0, toticmsentsai = 0, toticmsiteentsa = 0, toticmsserentsa = 0, toticmsubcalent = 0, totipientsai = 0, totserentsai = 0, totmeripientsai = 0, totissentsai = 0, totirrfentsai = 0, totbseicmsentsa = 0, totbseicmiteent = 0, totbseicmserent = 0, totbseicmssuben = 0, totbseipientsai = 0, totbseissentsai = 0, totbseirrfentsa = 0, totdigentsai = 0, totcomentsai = 0, totcomvenentsai = 0, totcomcadentsai = 0, totcomcordvenen = 0, totcomproentsai = 0, desiteentsai = 0, desserentsai = 0, submerentsai = 0, subserentsai = 0, valoutentsai = 0, valfreentsai = 0, valsgrentsai = 0, valfrecnhentsai = 0, valsegentsai = 0, nroiteentsai = 0, nroserentsai = 0, nrorenentsai = 0, NfCupFisEntSai = 0, SerNfCupFisEnts = '', ChaveNFeentsai = '', ChvNFCeentsai = ''; ";

		// 2. Itens da Nota - CÓPIA DIRETA SIMPLIFICADA (Sem os cálculos e rateios complexos)
		$SQL .= "SELECT * INTO $Tabela1 FROM NOTAS1 WITH (nolock) " . $where_orig . "; ";
		$SQL .= "UPDATE $Tabela1 SET tipentsai = $v_tipentsai, nroentsai = $v_novanota, lanentpen = 0, lancmvproentsai = 0, movestentsai = 0, qntfisestentsai = 0, qntconestentsai = 0, seqitedeventsai = seqiteentsai; ";

		// 3. Financeiro (Notas3)
		$SQL .= "SELECT * INTO $Tabela3 FROM NOTAS3 WITH (nolock) " . $where_orig_n3 . "; ";
		$SQL .= "UPDATE $Tabela3 SET tipentsai = $v_tipentsai, nroentsai = $v_novanota, diaplapag = 999, tiptip = 'R', ctaplapag = 0, lanplapag = 0, seqbaiplapag = 0, valcomplapag = 0, nrolanfrecxa = 0, numfrecxa = 0, percomvenplapag = 0, valcomvenplapag = 0, banchqplapag = 0, cntchqplapag = '', emichqplapag = '', cpfemichqplapag = '', nrochqplapag = '', nagechqplapag = '', valcomvndplapag = 0, valcomcadplapag = 0, valcomproplapag = 0, lantarplapag = 0, valtarplapag = 0, cencusplapag = 0, hispadentsai = 0, cmphisentsai = '', clipdvplapag = 0, codtipcreentsai = 0, tiptipcreentsai = '', lanbaicreterc = 0, nroadclientsai = 0, valcomcordvenpl = 0, codOSPlaentsai = 0, nronsucartnf = '', seqcntcor = 0, codforlan = 0, desforlan = '', valapurpdv = 0, valdifres = 0, valconfcaixa = 0, valdifconf = 0, landifrespdv = 0, oriplapag = '', usuconfcaixa = '', landifresfcx = 0, nrocntcor = '', guidboletoplano = '', urlboletoplano = '', numboletoplano = '', sitboletoplano = ''; ";

		// 4. Efetiva as inserções nas tabelas oficiais e dropa os rascunhos locais (#)
		$SQL .= "INSERT INTO notas SELECT * FROM $Tabela0 WHERE nroentsai = $v_novanota; ";
		$SQL .= "INSERT INTO notas1 SELECT * FROM $Tabela1 WHERE nroentsai = $v_novanota; ";
		$SQL .= "INSERT INTO notas3 SELECT * FROM $Tabela3 WHERE nroentsai = $v_novanota; ";
		$SQL .= "DROP TABLE $Tabela0; DROP TABLE $Tabela1; DROP TABLE $Tabela3; ";

		sc_exec_sql($SQL);

		// 5. Aplica a Matriz Fiscal do CFOP para Vendas
		AplicaCFOPVendas($v_tipentsai, $v_novanota);

		// 6. Referência da Nota de Origem e Limpeza do Financeiro do Cliente
		$where_notaref = ($v_orig_tipentsai > 0)
			? " WHERE tipentsai = " . $v_orig_tipentsai . " AND nroentsai = " . $v_nroentsai
			: " WHERE nroentsai = " . $v_nroentsai;
			
		sc_lookup(notaref, "SELECT datemientsai, ChvNFCeentsai, ChaveNFeentsai, clientsai FROM notas WITH (nolock) " . $where_notaref);
		
		if (!empty({notaref}) && isset({notaref}[0][0])) {
			InsereNotaRef($v_tipentsai, $v_novanota, {notaref});

			$_clientsai = {notaref}[0][3];
			$sql_limpa_fin = "SELECT N3.seqplapag 
							  FROM NOTAS3 N3 WITH (nolock) 
							  LEFT OUTER JOIN RECPAG0 R0 WITH (nolock) ON R0.tiptit = N3.tiptitplapag AND R0.seqtit = N3.titplapag 
							  WHERE N3.tipentsai = " . $v_tipentsai . " 
								AND N3.nroentsai = " . $v_novanota . " 
								AND R0.codclitit <> " . sc_sql_injection($_clientsai);
								
			sc_lookup(tb_plano, $sql_limpa_fin);
			if (!empty({tb_plano})) {
				foreach ({tb_plano} as $plano) {
					if (isset($plano[0])) {
						sc_exec_sql("DELETE FROM NOTAS3 WHERE tipentsai = " . $v_tipentsai . " AND nroentsai = " . $v_novanota . " AND seqplapag = " . (int)$plano[0]);
					}
				}
			}
		}
		return $v_novanota;
	}

	function AplicaCFOPVendas($tipentsai, $NovaNota) {
		$tipentsai = (int)$tipentsai;
		$NovaNota  = (int)$NovaNota;
		
		$sql_hdr = "UPDATE N 
					SET N.cfopentsai = 
						CASE 
						WHEN C.codcfopdev > 0 OR C.CodCfopDev2 > 0 THEN 
							CASE WHEN N.toticmsubcalent > 0 AND C.CodCfopDev2 > 0 THEN C.CodCfopDev2 ELSE C.codcfopdev END
						ELSE
							CASE 
							WHEN SUBSTRING(LTRIM(STR(N.cfopentsai)), 1, 1) = '5' AND SUBSTRING(LTRIM(STR(N.cfopentsai)), 2, 3) = '102' THEN 1202
							WHEN SUBSTRING(LTRIM(STR(N.cfopentsai)), 1, 1) = '6' AND SUBSTRING(LTRIM(STR(N.cfopentsai)), 2, 3) = '102' THEN 2202
							WHEN SUBSTRING(LTRIM(STR(N.cfopentsai)), 1, 1) = '7' AND SUBSTRING(LTRIM(STR(N.cfopentsai)), 2, 3) = '102' THEN 3202
							WHEN SUBSTRING(LTRIM(STR(N.cfopentsai)), 1, 1) = '5' AND SUBSTRING(LTRIM(STR(N.cfopentsai)), 2, 3) = '405' THEN 1411
							WHEN SUBSTRING(LTRIM(STR(N.cfopentsai)), 1, 1) = '6' AND SUBSTRING(LTRIM(STR(N.cfopentsai)), 2, 3) = '405' THEN 2411
							WHEN SUBSTRING(LTRIM(STR(N.cfopentsai)), 1, 1) = '7' AND SUBSTRING(LTRIM(STR(N.cfopentsai)), 2, 3) = '405' THEN 3411
							WHEN SUBSTRING(LTRIM(STR(N.cfopentsai)), 1, 1) = '5' AND SUBSTRING(LTRIM(STR(N.cfopentsai)), 2, 3) = '101' THEN 1201
							WHEN SUBSTRING(LTRIM(STR(N.cfopentsai)), 1, 1) = '6' AND SUBSTRING(LTRIM(STR(N.cfopentsai)), 2, 3) = '101' THEN 2201
							WHEN SUBSTRING(LTRIM(STR(N.cfopentsai)), 1, 1) = '7' AND SUBSTRING(LTRIM(STR(N.cfopentsai)), 2, 3) = '101' THEN 3201
							END
						END
					FROM notas N WITH (rowlock)
					LEFT OUTER JOIN cfops C WITH (nolock) ON C.codcfop = N.cfopentsai 
					WHERE N.tipentsai = $tipentsai AND N.nroentsai = $NovaNota";
		sc_exec_sql($sql_hdr);

		$sql_ite = "UPDATE N1 
					SET N1.cfopiteentsai = 
						CASE 
						WHEN C.codcfopdev > 0 OR C.CodCfopDev2 > 0 THEN 
							CASE WHEN (N1.icmsubentsai > 0 OR SUBSTRING(N1.codtriicmentsai, 2, 2) = '60') AND C.CodCfopDev2 > 0 THEN C.CodCfopDev2 ELSE C.codcfopdev END
						ELSE
							CASE
							WHEN SUBSTRING(LTRIM(STR(N1.cfopiteentsai)), 1, 1) = '5' AND SUBSTRING(LTRIM(STR(N1.cfopiteentsai)), 2, 3) = '102' THEN 1202
							WHEN SUBSTRING(LTRIM(STR(N1.cfopiteentsai)), 1, 1) = '6' AND SUBSTRING(LTRIM(STR(N1.cfopiteentsai)), 2, 3) = '102' THEN 2202
							WHEN SUBSTRING(LTRIM(STR(N1.cfopiteentsai)), 1, 1) = '7' AND SUBSTRING(LTRIM(STR(N1.cfopiteentsai)), 2, 3) = '102' THEN 3202
							WHEN SUBSTRING(LTRIM(STR(N1.cfopiteentsai)), 1, 1) = '5' AND SUBSTRING(LTRIM(STR(N1.cfopiteentsai)), 2, 3) = '405' THEN 1411
							WHEN SUBSTRING(LTRIM(STR(N1.cfopiteentsai)), 1, 1) = '6' AND SUBSTRING(LTRIM(STR(N1.cfopiteentsai)), 2, 3) = '405' THEN 2411
							WHEN SUBSTRING(LTRIM(STR(N1.cfopiteentsai)), 1, 1) = '7' AND SUBSTRING(LTRIM(STR(N1.cfopiteentsai)), 2, 3) = '405' THEN 3411
							WHEN SUBSTRING(LTRIM(STR(N1.cfopiteentsai)), 1, 1) = '5' AND SUBSTRING(LTRIM(STR(N1.cfopiteentsai)), 2, 3) = '101' THEN 1201
							WHEN SUBSTRING(LTRIM(STR(N1.cfopiteentsai)), 1, 1) = '6' AND SUBSTRING(LTRIM(STR(N1.cfopiteentsai)), 2, 3) = '101' THEN 2201
							WHEN SUBSTRING(LTRIM(STR(N1.cfopiteentsai)), 1, 1) = '7' AND SUBSTRING(LTRIM(STR(N1.cfopiteentsai)), 2, 3) = '101' THEN 3201
							END
						END
					FROM notas1 N1 WITH (rowlock)
					LEFT OUTER JOIN cfops C WITH (nolock) ON C.codcfop = N1.cfopiteentsai 
					WHERE N1.tipentsai = $tipentsai AND N1.nroentsai = $NovaNota";
		sc_exec_sql($sql_ite);
	}

	function InsereNotaRef($tipentsai, $NovaNota, $arr_notaref) {
		$tipentsai = (int)$tipentsai;
		$NovaNota  = (int)$NovaNota;
		
		if (empty($arr_notaref) || !isset($arr_notaref[0][0])) {
			return;
		}

		$datanfrefentsai = $arr_notaref[0][0];
		$ChvNFCeentsai   = isset($arr_notaref[0][1]) ? trim($arr_notaref[0][1]) : '';
		$ChaveNFeentsai  = isset($arr_notaref[0][2]) ? trim($arr_notaref[0][2]) : '';

		if ($ChvNFCeentsai !== '' || $ChaveNFeentsai !== '') {
			if ($ChvNFCeentsai !== '') {
				$ChvNFrefentsai = $ChvNFCeentsai;
				$modNFRefEntSai = '65';
			} else {
				$ChvNFrefentsai = $ChaveNFeentsai;    
				$modNFRefEntSai = '55';
			}

			$sql_insert = "INSERT INTO notas13 (tipentsai, nroentsai, seqRefNFe, ChvNFrefentsai, modNFRefEntSai, datanfrefentsai, tipRef) 
						   VALUES ($tipentsai, $NovaNota, 1, " . sc_sql_injection($ChvNFrefentsai) . ", " . sc_sql_injection($modNFRefEntSai) . ", " . sc_sql_injection($datanfrefentsai) . ", 0)";
			sc_exec_sql($sql_insert);
		}
	}

```

---

## Apêndice E — Código Go da camada de leitura do legado (removida no INT-002; commit `52e0f37^`)

Recuperável com `git show 52e0f37^:<caminho>`. Mantido aqui como ponto de partida. **Atenção**: o cursor `DatFimAlt` e o tipo de `codRegAlt` merecem revisão (ver seção 5.5).

### `internal/legacy/domain/log_altera.go`

```go
package domain

import "time"

// Tipos de alteração monitorados no LogAltera para o polling de sincronismo
const (
	TipoAltProduto    = "P" // Produto
	TipoAltPrecoVenda = "V" // Preço de venda
	TipoAltCusto      = "U" // Custo
)

// LogAltera mapeia a tabela de log de alterações do ERP legado (FOCCO_ERP), usada
// como cursor de polling para identificar produtos/preços/custos alterados desde a última sincronização.
type LogAltera struct {
	TipoAlt   string    `gorm:"column:TipoAlt" json:"tipo_alt"`
	DatFimAlt time.Time `gorm:"column:DatFimAlt" json:"dat_fim_alt"`
	CodRegAlt string    `gorm:"column:codRegAlt" json:"cod_reg_alt"`
}

// TableName especifica o nome da tabela no SQL Server
func (LogAltera) TableName() string {
	return "LogAltera"
}
```

### `internal/legacy/domain/cad_seq.go`

```go
package domain

// CadSeq mapeia a tabela de sequências do ERP legado (FOCCO_ERP), usada para gerar
// números sequenciais de documentos (ex.: "NOT" para notas) via o padrão GetSequencia.
type CadSeq struct {
	CodSeq string `gorm:"column:codseq" json:"cod_seq"`
	DesSeq string `gorm:"column:desseq" json:"des_seq"`
	NumSeq int64  `gorm:"column:numseq" json:"num_seq"`
}

// TableName especifica o nome da tabela no SQL Server
func (CadSeq) TableName() string {
	return "CADSEQ"
}
```

### `internal/legacy/domain/cencus.go`

```go
package domain

// Cencus mapeia a tabela de empresas do ERP legado (FOCCO_ERP). Usada para configurar
// a empresa vinculada à Loja Integrada (codemp).
type Cencus struct {
	CodCencus int    `gorm:"column:codcencus" json:"cod_cencus"`
	DesCencus string `gorm:"column:descencus" json:"des_cencus"`
	CgcCencus string `gorm:"column:cgccencus" json:"cgc_cencus"`
}

// TableName especifica o nome da tabela no SQL Server
func (Cencus) TableName() string {
	return "CENCUS"
}
```

### `internal/legacy/domain/loc_arm_model.go`

```go
package domain

// LocArm mapeia a tabela de locais de armazenamento do ERP legado (FOCCO_ERP).
// Usada para configurar o local oficial e o local de reserva provisória de estoque
// das vendas originadas na Loja Integrada.
type LocArm struct {
	CodLocAm          int    `gorm:"column:CodLocAm" json:"cod_loc_am"`
	DesLocAm          string `gorm:"column:DesLocAm" json:"des_loc_am"`
	VMaisLocalEmpresa int    `gorm:"column:VMais_Local_Empresa" json:"v_mais_local_empresa"`
	TipEstoque        string `gorm:"column:tipestoque" json:"tip_estoque"`
	TipeRc            string `gorm:"column:tiperc" json:"tipe_rc"`
}

// TableName especifica o nome da tabela no SQL Server
func (LocArm) TableName() string {
	return "LOCARM"
}
```

### `internal/legacy/repository/log_altera_repository.go`

```go
package repository

import (
	"time"

	"lumini-hub/api.integrations/internal/legacy/domain"

	"gorm.io/gorm"
)

// LogAlteraRepository lê o log de alterações do ERP legado usado como cursor de polling
type LogAlteraRepository interface {
	FindChangesSince(cursor time.Time, tipos []string) ([]domain.LogAltera, error)
}

// GormLogAlteraRepository implementa LogAlteraRepository usando GORM sobre o SQL Server
type GormLogAlteraRepository struct {
	db *gorm.DB
}

// NewLogAlteraRepository cria um novo repository de leitura do LogAltera
func NewLogAlteraRepository(db *gorm.DB) LogAlteraRepository {
	return &GormLogAlteraRepository{db: db}
}

// FindChangesSince retorna as alterações registradas após o cursor informado, filtrando pelos tipos desejados
// (ex.: TipoAltProduto, TipoAltPrecoVenda, TipoAltCusto)
func (r *GormLogAlteraRepository) FindChangesSince(cursor time.Time, tipos []string) ([]domain.LogAltera, error) {
	var changes []domain.LogAltera
	err := r.db.
		Where("DatFimAlt > ?", cursor).
		Where("TipoAlt IN ?", tipos).
		Order("DatFimAlt asc").
		Find(&changes).Error
	if err != nil {
		return nil, err
	}
	return changes, nil
}
```

### `internal/legacy/repository/sequence_repository.go`

```go
package repository

import "gorm.io/gorm"

// SequenceRepository replica, no Go, o padrão GetSequencia do ERP legado: consulta o número
// atual da sequência em CADSEQ com lock, incrementa e persiste, retornando o próximo número.
type SequenceRepository interface {
	Next(codSeq string) (int64, error)
}

// GormSequenceRepository implementa SequenceRepository usando GORM sobre o SQL Server
type GormSequenceRepository struct {
	db *gorm.DB
}

// NewSequenceRepository cria um novo repository de sequências
func NewSequenceRepository(db *gorm.DB) SequenceRepository {
	return &GormSequenceRepository{db: db}
}

// Next retorna o próximo número da sequência identificada por codSeq (ex.: "NOT"), criando o
// registro em CADSEQ com valor inicial 1 caso ainda não exista. Toda a operação roda dentro de
// uma transação com WITH (UPDLOCK) para evitar que duas requisições concorrentes obtenham o
// mesmo número, replicando o comportamento do GetSequencia original.
func (r *GormSequenceRepository) Next(codSeq string) (int64, error) {
	var next int64

	err := r.db.Transaction(func(tx *gorm.DB) error {
		var current int64
		result := tx.Raw("SELECT numseq FROM CADSEQ WITH (UPDLOCK) WHERE codseq = UPPER(?)", codSeq).Scan(&current)
		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected == 0 {
			// Nenhuma linha encontrada: cria a sequência com valor inicial 1
			next = 1
			return tx.Exec("INSERT INTO CADSEQ (codseq, desseq, numseq) VALUES (UPPER(?), '', 1)", codSeq).Error
		}

		next = current + 1
		return tx.Exec("UPDATE CADSEQ SET numseq = ? WHERE codseq = UPPER(?)", next, codSeq).Error
	})

	if err != nil {
		return 0, err
	}
	return next, nil
}
```

### `internal/legacy/repository/cencus_repository.go`

```go
package repository

import (
	"lumini-hub/api.integrations/internal/legacy/domain"

	"gorm.io/gorm"
)

// CencusRepository lê as empresas cadastradas no ERP legado
type CencusRepository interface {
	FindAll() ([]domain.Cencus, error)
}

// GormCencusRepository implementa CencusRepository usando GORM sobre o SQL Server
type GormCencusRepository struct {
	db *gorm.DB
}

// NewCencusRepository cria um novo repository de empresas
func NewCencusRepository(db *gorm.DB) CencusRepository {
	return &GormCencusRepository{db: db}
}

// FindAll retorna todas as empresas cadastradas
func (r *GormCencusRepository) FindAll() ([]domain.Cencus, error) {
	var companies []domain.Cencus
	err := r.db.Order("codcencus asc").Find(&companies).Error
	if err != nil {
		return nil, err
	}
	return companies, nil
}
```

### `internal/legacy/repository/loc_arm_repository.go`

```go
package repository

import (
	"lumini-hub/api.integrations/internal/legacy/domain"

	"gorm.io/gorm"
)

// LocArmRepository lê os locais de armazenamento cadastrados no ERP legado
type LocArmRepository interface {
	FindAll() ([]domain.LocArm, error)
}

// GormLocArmRepository implementa LocArmRepository usando GORM sobre o SQL Server
type GormLocArmRepository struct {
	db *gorm.DB
}

// NewLocArmRepository cria um novo repository de locais de armazenamento
func NewLocArmRepository(db *gorm.DB) LocArmRepository {
	return &GormLocArmRepository{db: db}
}

// FindAll retorna todos os locais de armazenamento cadastrados
func (r *GormLocArmRepository) FindAll() ([]domain.LocArm, error) {
	var locations []domain.LocArm
	err := r.db.Order("CodLocAm asc").Find(&locations).Error
	if err != nil {
		return nil, err
	}
	return locations, nil
}
```

### `internal/legacy/repository/sequence_repository_test.go`

```go
package repository

import (
	"testing"

	"lumini-hub/common/config"
	"lumini-hub/common/database"
)

func TestSequenceRepository_Next(t *testing.T) {
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Erro ao carregar configurações: %v", err)
	}

	if cfg.SQLServer.Password == "" {
		t.Skip("Pulando teste de sequência SQL Server: senha não configurada")
	}

	db, err := database.InitSQLServerDB(cfg)
	if err != nil {
		t.Fatalf("Erro ao conectar ao SQL Server: %v", err)
	}

	repo := NewSequenceRepository(db)

	first, err := repo.Next("TEST_SEQ_API_INTEGRATIONS")
	if err != nil {
		t.Fatalf("Erro ao obter primeira sequência: %v", err)
	}

	second, err := repo.Next("TEST_SEQ_API_INTEGRATIONS")
	if err != nil {
		t.Fatalf("Erro ao obter segunda sequência: %v", err)
	}

	if second != first+1 {
		t.Errorf("Esperado que a sequência incrementasse em 1 (obtido %d após %d)", second, first)
	}
}
```

### Conexão com o SQL Server (removida de `common/config` e `common/database`)

```go
// SQLServerConfig armazena configurações do banco de dados SQL Server
type SQLServerConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

// DSN retorna a string de conexão para SQL Server
func (c *SQLServerConfig) DSN() string {
	query := url.Values{}
	query.Add("database", c.DBName)

	u := &url.URL{
		Scheme:   "sqlserver",
		User:     url.UserPassword(c.User, c.Password),
		Host:     fmt.Sprintf("%s:%s", c.Host, c.Port),
		RawQuery: query.Encode(),
	}
	return u.String()
}

// InitSQLServerDB inicializa e retorna a conexão GORM com o SQL Server.
// O nível do log depende de APP_ENV (ver newLogger).
func InitSQLServerDB(cfg *config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(sqlserver.Open(cfg.SQLServer.DSN()), &gorm.Config{
		Logger: newLogger(cfg.App.Env, nil),
	})
	if err != nil {
		return nil, err
	}

	return db, nil
}
```

### Código atual da Fase 1 reaproveitável (Postgres) — `webhook_service.go`

```go
package service

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"lumini-hub/api.integrations/internal/domain"
	"lumini-hub/api.integrations/internal/repository"
	"lumini-hub/common/database"
)

// ErrInvalidWebhookSecret é retornado quando o segredo do webhook está configurado e não confere
var ErrInvalidWebhookSecret = errors.New("segredo do webhook inválido")

// WebhookService recebe e persiste eventos de webhook crus (ex.: da Loja Integrada). O
// processamento do evento em um pedido de venda fica para a Fase 2, quando o payload real da
// Loja Integrada e o codtipnot estiverem confirmados.
type WebhookService struct {
	uow           repository.UnitOfWork
	configService *ConfigService
}

// NewWebhookService cria um novo WebhookService
func NewWebhookService(uow repository.UnitOfWork, configService *ConfigService) *WebhookService {
	return &WebhookService{uow: uow, configService: configService}
}

// ReceiveLojaIntegradaWebhook valida o segredo compartilhado (se já configurado) e grava o
// payload cru como um WebhookEvent pendente de processamento.
func (s *WebhookService) ReceiveLojaIntegradaWebhook(headers http.Header, rawBody []byte, providedSecret string) (*domain.WebhookEvent, error) {
	expectedSecret := s.configService.Get(KeyLiWebhookSecret)
	if expectedSecret != "" && providedSecret != expectedSecret {
		return nil, ErrInvalidWebhookSecret
	}

	payload := database.JSONB{}
	if err := json.Unmarshal(rawBody, &payload); err != nil {
		payload = database.JSONB{"raw": string(rawBody)}
	}

	headerSnapshot := database.JSONB{}
	for key, values := range headers {
		if len(values) > 0 {
			headerSnapshot[key] = values[0]
		}
	}

	event := &domain.WebhookEvent{
		Source:     "loja_integrada",
		Headers:    headerSnapshot,
		Payload:    payload,
		Status:     domain.WebhookStatusReceived,
		ReceivedAt: time.Now(),
	}

	err := s.uow.Execute(func(uow repository.UnitOfWork) error {
		return uow.WebhookEvents().Create(event)
	})
	if err != nil {
		return nil, err
	}

	return event, nil
}
```

