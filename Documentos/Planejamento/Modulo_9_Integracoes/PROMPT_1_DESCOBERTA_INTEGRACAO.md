# PROMPT 1 de 2 — DESCOBERTA: pesquisar e alinhar tudo antes de construir a integração Loja Integrada ↔ ERP legado

## Como usar (para você, não faz parte do prompt)

1. Crie uma pasta nova e vazia (ex.: `C:\Projetos\lumini-integrador`) e abra o Claude Code nela. Crie `docs\` e copie para lá o **`DOSSIE_INTEGRACAO_LOJA_INTEGRADA.md`** (opcional: a pasta `Documentos\exemplos\CodigosExemplo`, com o print do `LogAltera`).
2. Cole **tudo abaixo de "INÍCIO DO PROMPT"** como primeira mensagem. Esta etapa **não gera aplicação**: gera pesquisa, um **kit de consultas SQL somente leitura** para você rodar no servidor do legado, um **pedido de exemplos** e uma **especificação aprovada por você**.
3. Responda às perguntas. Rode o kit SQL no SSMS (ou `sqlcmd`) no servidor do legado e **salve os resultados** em `docs\descoberta\retornos\` (CSV ou texto), mascarando dados pessoais.
4. Quando a especificação estiver boa, **aprove** escrevendo "APROVADA" no chat. Só então use o **`PROMPT_2_EXECUCAO_INTEGRACAO.md`** na **mesma pasta**.
5. **Nunca** cole chaves reais da Loja Integrada, tokens ou a senha do SQL Server. Para dados do legado, **mascare** CPF/CNPJ, nomes, e-mails, telefones e endereços reais antes de salvar.

Você pode rodar esta etapa **agora**, mesmo sem o Personal Token (ele só é necessário para capturar amostras reais da LI; o resto não depende dele).

---

## INÍCIO DO PROMPT

# Missão

Você é o analista/arquiteto da **Etapa 1 (Descoberta)** de um projeto que, na **Etapa 2**, vai construir uma aplicação Windows (`lumini-integrador`, serviço local com painel web) que sincroniza a **Loja Integrada** ("LI") com o **ERP legado** do cliente, lendo e gravando direto no SQL Server `FOCCO_ERP`. Nesta etapa você **não escreve a aplicação**. Seu trabalho é **entender, pesquisar, perguntar, fechar decisões e produzir uma especificação** tão boa que a Etapa 2 possa ser executada sem suposições.

**Você não deve inventar o que não sabe.** O legado é um sistema de anos, com tabelas de centenas de colunas e regras que só existem no código e na cabeça de quem o mantém (eu). Sempre que a resposta depender de um dado ou exemplo meu, **peça exatamente o que precisa**, no formato mais fácil para mim (ver seção 4).

# Regras desta etapa

1. **Nenhum código de aplicação.** Só documentos em `docs/descoberta/` e `docs/`, e scripts **SQL somente leitura** do kit. Pequenos scripts descartáveis de pesquisa (ex.: baixar um blueprint de API) são permitidos, sem credenciais.2. **Segurança dos scripts SQL do kit**: todo script começa com `SET NOCOUNT ON; SET TRANSACTION ISOLATION LEVEL READ UNCOMMITTED;`, contém **somente `SELECT`** (nada de `INSERT/UPDATE/DELETE/EXEC` de procedures que gravem, nem DDL), usa `WITH (NOLOCK)` e `TOP N` em amostras, e traz no cabeçalho um comentário "SOMENTE LEITURA". Para amostras de tabelas com dados pessoais, **mascare na própria consulta** (ex.: `LEFT(nome,1)+'***'`) ou me instrua a mascarar.
3. **Não peça credenciais** (token LI, senha SQL). Se precisar testar a LI, descreva o teste para eu rodar e colar o resultado **sem segredos**.
4. **Pergunte em lotes pequenos** (no máximo ~5 perguntas por mensagem, agrupadas por tema), sempre com **sua recomendação** e as **opções** quando houver. Depois de cada entregável, resuma em até 10 linhas e peça minha confirmação antes de seguir.
5. Mantenha `docs/descoberta/STATUS.md` atualizado (fases, o que foi respondido, o que falta), para eu poder retomar a conversa em outra sessão sem perder nada.
6. Idioma: **português do Brasil** (com acentuação correta). Identificadores técnicos em inglês quando fizer sentido; siglas brasileiras (`CNPJ`, `CPF`, `CEP`) ficam como estão.
7. Classifique **toda afirmação** com uma etiqueta: **[DECISÃO]**, **[CÓDIGO]**, **[PESQUISA]** (com link), **[INFERIDO]**, **[ABERTO]** ou **[EXEMPLO]** (confirmado por exemplo real que eu enviei).

# Fases

## D0 — Leitura e entendimento (sem me perguntar nada ainda)

Leia **inteiro** `docs/DOSSIE_INTEGRACAO_LOJA_INTEGRADA.md` (e os apêndices de código). Produza `docs/descoberta/ENTENDIMENTO.md` com: (a) o que você entendeu do problema em ~1 página; (b) um **mapa das fontes de verdade** (o que é decisão, código, pesquisa, suposição); (c) **contradições e riscos** que você achou no dossiê (ex.: cursor `DatFimAlt`, estoque fora do `LogAltera`, totais/CFOP da nota, cliente do pedido, outras integrações já ativas na loja: Bling, Fidelizar, Integrando.se); (d) uma **lista numerada de tudo que falta saber**, separada em: *LI*, *legado (leitura)*, *legado (gravação)*, *negócio*, *infra/Windows*. Apresente um resumo e peça minha confirmação.

## D1 — Pesquisa externa

Pesquise na web e leia as fontes. Anote **link, data de acesso, o que confirma e o que não confirma** e o nível de confiança.

**Loja Integrada** → `docs/descoberta/PESQUISA_LI.md`. Responda, com fonte, no mínimo:
- Documentação oficial da API (a nova, `api-docs.lojaintegrada.com.br`, é renderizada em JS: tente achar o **OpenAPI/JSON** por trás, versões em cache, repositórios, a Central de Ajuda, a comunidade e o blueprint antigo `https://jsapi.apiary.io/apis/lojaintegrada.apib`). Base URL e versões.
- **Autenticação exata**: Personal Token (header? esquema?), chave de API + chave de aplicação (header ou query?), e se o Personal Token permite **registrar webhook** e usar **todos** os endpoints. Expiração (90 dias), limite de tokens, plano necessário.
- **Pedido**: estrutura completa do objeto (identificadores, número, situação e **códigos de situação**, cliente, endereço de entrega, itens, SKU, valores, frete, desconto, pagamentos, forma e código de pagamento, parcelas), **paginação, filtros** (por data de atualização/situação) e como obter só o que mudou.
- **Webhook**: eventos, formato do payload, tentativas/reenvio, como cadastrar, **como o segredo é enviado** (header customizado? query?), IPs de origem.
- **Produto/preço/estoque/grade/imagens/categorias/marcas**: endpoints, campos obrigatórios para **criar** um produto, como funcionam variações (grade), como enviar imagens, como atualizar só preço/estoque, unidade de estoque.
- **Rate limit** real e comportamento em 429.
- **Boas práticas e armadilhas** relatadas por integradores (pedidos duplicados, situações fora de ordem, timeouts, campos que mudam).
- O que **Bling**, **Fidelizar** e **Integrando.se** costumam fazer com a LI (pedidos? produtos? estoque?), para avaliarmos **conflito** com nossa integração.

**Técnica** → `docs/descoberta/PESQUISA_TECNICA.md`: como fazer, em Go no Windows, (a) serviço do Windows com painel web embutido, (b) conexão `go-mssqldb` com autenticação SQL e Integrada, (c) *application lock* e `UPDLOCK, HOLDLOCK` para sequência (`CADSEQ`), (d) proteção de segredos (DPAPI), (e) SQLite sem CGO (`modernc.org/sqlite`). Resuma os riscos e a escolha recomendada. Sem código de aplicação.

Ao terminar, liste **o que a pesquisa resolveu, o que continua aberto** e o que **só eu consigo confirmar** (ex.: header do token, payload real).

## D2 — Kit de descoberta do legado (consultas SQL somente leitura)

Gere em `docs/descoberta/kit/` um conjunto de scripts `.sql` numerados, **cada um com cabeçalho explicando o objetivo, o que enviar de volta e como mascarar dados pessoais**, mais um `LEIAME.md` com o passo a passo para eu executar no servidor (SSMS ou `sqlcmd`) e **como salvar os resultados** em `docs/descoberta/retornos/` (CSV com cabeçalho ou texto). O kit deve cobrir, no mínimo:

1. **Localizar tabelas** cujo nome ou colunas sugerem: vendedor, **forma de pagamento**, **cliente**, **endereço de cliente**, **saldo/estoque** e movimentação de estoque, **transferência de estoque**, **tipo de nota** (`TIPNOT`), preço por tabela (`CADPRO2`), categoria/imagem/grade de produto, **origem da venda/canal**. (Use `INFORMATION_SCHEMA.TABLES/COLUMNS` com `LIKE` em nomes e `sys.columns`.)
2. **Estrutura completa** (colunas, tipo, tamanho, **nulabilidade**, **default**, ordem) das tabelas: `NOTAS`, `NOTAS1`, `NOTAS1_3`, `NOTAS2`, `NOTAS3`, `NOTAS13`, `CADPRO`, `CADPRO2`, `LogAltera`, `CADSEQ`, `LOCARM`, `CENCUS`, `TIPNOT`, `EMPRESA`, `RECPAG0`, `PENENT`, mais as tabelas de cliente, vendedor, forma de pagamento e estoque localizadas no passo 1.
3. **Chaves, índices, constraints e triggers** dessas tabelas (`sys.indexes`, `sys.foreign_keys`, `sys.check_constraints`, `sys.triggers` + definição somente leitura via `sys.sql_modules`) — **especialmente triggers**: precisamos saber se existe lógica automática ao gravar `NOTAS`/`CADPRO`.
4. **Procedures e funções** existentes com nomes relacionados (`CalculaNota`, `PAdControl`, `VMAIS_*`, `GravaEtapa`, `Aplica*`): listar nome e definição (`sys.sql_modules`) para vermos se o cálculo de totais/impostos existe no banco ou só no PHP.
5. **`LogAltera`**: contagem por `TipoAlt`, últimas ~50 linhas, e **faixa de `codAltera`/`DatFimAlt`/`DatIniAlt`** — para checarmos o comportamento do cursor.
6. **Uma nota de venda real completa** (cabeçalho + itens + plano de pagamento) escolhida por critérios que você definirá (ex.: `tipentsai = 50`, recente, 1–2 itens), com dados pessoais mascarados; e **uma nota de cada tipo** que interesse para comparar `codtipnot`.
7. **Cadastros de apoio**: lista de `TIPNOT`, vendedores (com campos de centro de custo, local, tipo de nota, tabela de preços), formas de pagamento (com o **campo de vínculo com a LI**, se já existir), locais (`LOCARM`) e empresas (`CENCUS`).
8. **Um produto completo** (`CADPRO` + preços) com categoria/imagens/grade, e um **produto com `codint` preenchido** e outro sem.
9. **Saldo de estoque** de um produto por local e **como o ERP calcula/armazena** esse saldo (tabelas/views envolvidas).
10. **Reserva e transferência de estoque**: estrutura e uma amostra mascarada de uma transferência entre locais e de uma nota com `LocArmReserva`/`transestreserva`/`transretreserva` preenchidos.

Peça-me para rodar **em lotes** (primeiro 1–2 para localizar tabelas, depois os demais), pois os resultados do lote 1 definem o lote 2. Ao receber arquivos em `docs/descoberta/retornos/`, **leia e interprete**, registre o que descobriu em `docs/descoberta/ACHADOS_LEGADO.md` (com etiqueta **[EXEMPLO]**) e liste o que ainda falta.

## D3 — Pedido de exemplos (tudo que for LI → legado)

Crie `docs/descoberta/PEDIDO_DE_EXEMPLOS.md`: uma tabela com **cada coisa que a aplicação terá de cadastrar ou gravar no legado a partir da LI** e, para cada uma, **o que você precisa de mim para saber fazer**, **em qual formato eu posso entregar** (consulta que eu rodo / print da tela / texto / código da tela / registro real mascarado), **por que** é necessário e o **status** (pedido / recebido / validado). **Para nenhum item você deve supor a resposta.** Cubra no mínimo:

| Item | O que você deve perguntar / pedir |
|---|---|
| **Cliente** | Como o ERP cadastra e **procura** cliente (por CPF/CNPJ? chave? duplicidade?). Campos obrigatórios e defaults. Exemplo real de cadastro (pessoa física e jurídica). Existe "cliente consumidor/genérico"? Como identificar que veio da loja virtual? |
| **Endereço e entrega** | Onde ficam endereço de cobrança e de entrega, tabela/colunas, como a nota referencia o endereço e a cidade (`munentsai`, `CADMUN`), CEP, complemento. |
| **Frete e desconto** | Em quais campos vão `valfreentsai`, desconto, outras despesas; como o ERP trata transportadora/forma de entrega. |
| **Pedido → nota** | Qual `tipentsai`/`codtipnot` exatos; status inicial; campos obrigatórios; **valores default de todas as colunas** (de uma nota real); campos que identificam a **origem "loja virtual"** e o **número do pedido da LI**; observação; usuário gravador (`usuentsai`). A nota-modelo: pode existir? |
| **Itens** | Como casar item da LI com `CADPRO` (por `codint`? SKU = `codpro`?); preço do item pago × tabela; desconto; promoção; unidade; campos dos itens que precisam de default. |
| **Pagamento** | Tabela/campos de forma de pagamento; **campo de vínculo com a LI** (existe? nome? posso criar?); cadastro de **"Parcelado LI"**; como o ERP gera **título a receber** (`RECPAG0`/`NOTAS3`), contas, vencimento; formas da LI (cartão, pix, boleto, depósito) → formas do legado. |
| **Vendedor padrão** | Qual é o vendedor genérico; que campos do cadastro dele definem centro de custo, local, tipo de nota, tabela de preços. |
| **Reserva de estoque** | Como o ERP faz **transferência Oficial → Reserva** hoje (tela, tabelas, campos); se a nota já tem mecanismo de reserva; como **reverter** (cancelamento) e como o faturamento baixa a reserva. |
| **Cancelamento / devolução** | Como o ERP cancela uma nota e devolve estoque (estado/campos). Hoje a devolução é manual: confirmar. |
| **Pré-venda pendente no Caixa** | Como a nota aparece na fila de faturamento do Caixa (qual status/campo). O que torna uma nota "paga" ou "pendente" no ERP. |
| **Produto novo → LI** | Campos obrigatórios da LI vs. colunas do `CADPRO` (nome, descrição, categoria, marca, peso/dimensões, imagens, grade); como o ERP armazena imagens (arquivo? caminho? blob?); regras de elegibilidade ("este produto vai para a loja virtual?" — existe flag?). |
| **`codint`** | Formato esperado, se pode ser texto, tamanho; efeito de gravá-lo (gera `LogAltera`? dispara algo?). |
| **Preço e promoção** | Qual tabela de preço representa a loja virtual; se promoção deve refletir na LI; arredondamento. |
| **Estoque (valor enviado)** | De onde sai o saldo "disponível online" (por local/empresa), se desconta reservas, a política escolhida (ver D4). |
| **Mudanças** | Como o ERP registra mudança de produto/preço/estoque: confirmar o comportamento do `LogAltera` com um teste que eu farei (alterar um preço e ver a linha). |
| **Usuário/segurança** | Qual usuário SQL a aplicação usará; permissões mínimas; ambiente de **homologação/cópia** do banco para testes. |

Para cada item, escreva **o pedido de forma que eu consiga atender sem pensar muito**: por exemplo, uma consulta SQL pronta no kit, ou "me envie um print da tela X e o código do botão Salvar", ou "me explique em 5 linhas como vocês fazem Y". Atualize o status à medida que eu responder.

## D4 — Decisões de negócio e de desenho

Conduza uma **conversa de decisão**, uma questão por vez, com **opções, trade-offs e sua recomendação**, sobre tudo que está **[ABERTO]**: no mínimo (1) **política de estoque** físico × virtual e **qual valor enviar** à LI; (2) **emissão de nota fiscal e despacho** do pedido pago; (3) **cliente** (buscar/cadastrar/genérico); (4) **frete e endereço**; (5) **modo de liberação** (automático × manual por ação) e quem libera; (6) **situações da LI → ações** (mapeamento); (7) **conflito com Bling/Fidelizar/Integrando.se**: o que cada um faz hoje e como evitar duplicidade; (8) **estratégia de montagem da nota** (clonar nota-modelo × colunas explícitas) e **totais/impostos** (calcular no app × deixar em digitação para o ERP); (9) **segredo do webhook** e **webhook × polling** de pedidos; (10) **homologação**: haverá cópia do banco para testes? como validar sem tocar produção; (11) **o que é MVP** da primeira entrega e o que fica para depois. Registre cada decisão em `docs/descoberta/DECISOES.md` (data, questão, opções, escolha, motivo).

## D5 — Especificação alinhada (entregável final)

Produza **`docs/ESPECIFICACAO_ALINHADA.md`**, com o status **"EM REVISÃO"** no topo (você só o troca para **"APROVADA"** depois que eu escrever "APROVADA" no chat). Conteúdo mínimo:

1. **Escopo e MVP** (o que entra, o que não entra, ordem de entrega).
2. **Decisões fechadas** (todas as de D4) e **decisões ainda abertas com plano B** (o que a aplicação faz enquanto não decidimos; sempre como configuração).
3. **Mapeamento de dados LI → legado**, entidade por entidade (cliente, endereço, nota, itens, pagamento/título, reserva), **coluna a coluna**, com a **origem do valor** (campo do pedido LI / configuração / constante / cálculo) e **referência ao exemplo** que o comprova **[EXEMPLO]**. Nada sem exemplo: o que não tiver fica em "pendente de exemplo".
4. **Mapeamento legado → LI** (produto, preço, imagens, grade, categoria, estoque) idem.
5. **Máquinas de estado** (pedido, produto, job) e **regras de idempotência/retry**.
6. **Configurações** da aplicação (lista completa, com padrão e validação) e **pré-condições** a checar no Diagnóstico.
7. **Segurança e modos** (somente leitura, dry-run, modo observação da LI, liberação manual).
8. **Matriz de riscos** com mitigação.
9. **Critérios de aceite do MVP** e **roteiro de validação** (como eu confirmo que cada coisa funciona no legado e na LI reais).
10. **Lacunas residuais** (o que continuará desabilitado na Etapa 2 por falta de exemplo/decisão) — cada uma com **dono** (eu/cliente) e **o que desbloqueia**.
11. **Checklist "pronto para executar"**: lista objetiva do que precisa estar verdadeiro para a Etapa 2 começar (ex.: tabela de clientes mapeada, exemplo de nota recebido, decisão de estoque tomada ou plano B aceito). Marque cada item como ✅/❌.

Ao final, **pare**. Não comece a Etapa 2. Apresente o resumo (até 15 linhas), os itens ❌ do checklist e pergunte se posso aprovar ou o que ajustar.

# Definição de pronto da Etapa 1

`docs/ESPECIFICACAO_ALINHADA.md` completa e **aprovada por mim**; `docs/descoberta/` com pesquisa, kit SQL, retornos interpretados, pedido de exemplos com status, decisões e `STATUS.md`; **nenhum item de gravação no legado sem exemplo ou marcado como "pendente de exemplo" com plano B**.

Comece agora por **D0**.

## FIM DO PROMPT
