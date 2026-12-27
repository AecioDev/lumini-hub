# Tarefa de frontend: tela de Fornecedores, CEP que pergunta antes de sobrescrever e aviso de sistema fora do ar

- **Sprint:** 1
- **Situação:** Concluída (rodada 2)
- **IDs:** COM-001 (frontend), CFG-062 (CEP) e CFG-063 (sistema fora do ar)
- **Escrita em:** 26/12/2026
- **Áreas:** `.claude/rules/frontend.md`
- **Depende de:** backend de Fornecedores, aprovado e em commit (`6b80020`). Contrato da API: `Backend/microservices/api.core/internal/domain/supplier.go` e o Swagger

## Objetivo

Entregar as telas de Fornecedores com os mesmos recursos das de Clientes, reaproveitando o que já existe, e fazer a consulta de CEP perguntar antes de trocar um endereço já preenchido, nos dois cadastros. E avisar que o sistema está fora do ar, em vez de dizer que a senha está errada.

## Decisões fechadas

1. **Rotas:** `/suppliers` (a mesma dos dois itens "Fornecedores" do menu), `/suppliers/create` e `/suppliers/:id/edit`.
2. **Permissões:** `suppliers.view`, `suppliers.create`, `suppliers.edit` e `suppliers.delete`, já existentes.
3. **Regras iguais às de Clientes:** nome completo num campo só na pessoa física; nome fantasia e razão social na jurídica; CPF opcional; CNPJ obrigatório na jurídica, com ou sem letras; pelo menos um contato; endereços opcionais; um principal por lista.
4. **Celular:** pode ser o mesmo de outro fornecedor ou de um cliente. Só não pode repetir na lista do próprio fornecedor, regra que o schema comum já tem.
5. **CEP:** pergunta **só quando for sobrescrever** algo já preenchido. Com os campos vazios, preenche direto.
6. **Sem parte fiscal**, condições de pagamento, categorias ou vínculo com produtos.

## O que entra

### Telas de Fornecedores
- **Lista:** igual à de Clientes: busca única no servidor (`POST /suppliers/filter`, campo `search`), filtros de tipo de pessoa e status, mesmas colunas (a segunda se chama "Fornecedor"), cartões no celular, volta à página anterior quando a exclusão esvazia a última, e ações conforme a permissão. A confirmação de excluir avisa que contatos e endereços também saem.
- **Detalhes:** gaveta com dados, observação, contatos e endereços.
- **Cadastro e edição:** página inteira, em duas abas ("Dados e contatos" e "Endereços"), com os erros da API no campo certo e a aba dele aberta.
- Textos com "fornecedor" em títulos, botões, mensagens e estados de erro (não encontrado, sem permissão). Breadcrumb: "Novo Fornecedor" e "Editar Fornecedor".
- Alinhar `types/supplier.ts` e `supplier-service.ts` ao contrato novo: `contacts`, `addresses`, `notes` no detalhe, `person_type` na edição e `search` no filtro.

### Reaproveitar, sem copiar
- As telas dos dois cadastros são iguais, a não ser por textos, rotas, permissões e service. Extrair de Clientes o que é comum (formulário, valores do formulário, schema, gaveta e lista) para componentes que recebem essas diferenças. O backend fez o mesmo (`domain/person.go`).
- O Executor escolhe a divisão e os nomes. O que não pode: duas cópias da mesma tela, nem mudança de comportamento em Clientes, fora o CEP.
- Contatos, endereços, cidade, máscaras, documento e nome já estão prontos: usar como estão.

### CEP pergunta antes de sobrescrever (`AddressesFields`)
- **Quando pergunta:** a consulta funcionou e pelo menos um entre logradouro, bairro e cidade está preenchido com valor **diferente** do encontrado. A comparação ignora maiúsculas, acentos e espaços a mais. Campo que a consulta trouxe vazio não conta.
- **Quando não pergunta:** campos vazios, valores iguais, ou conteúdo que veio da consulta de um CEP anterior e não foi mexido (hoje já é apagado no início da nova consulta).
- **Edição:** o endereço gravado conta como preenchido. Trocar o CEP dele por outro válido pergunta.
- **A pergunta:** uma confirmação com o CEP consultado e o endereço encontrado (logradouro, bairro e cidade/UF), "Usar este endereço?", com os botões "Usar este endereço" e "Manter o que está". Fechar ou apertar Esc equivale a manter.
- **Usar:** troca logradouro, bairro e cidade pelos encontrados, sem trocar nada por vazio. Número e complemento nunca mudam.
- **Manter:** nenhum campo muda; o CEP continua o digitado, para a pessoa corrigir se for o caso.
- Se o CEP mudar, ou o endereço for removido, enquanto a consulta ou a pergunta estiver aberta, o resultado antigo é descartado. Responder não envia nem perde o formulário.
- Falha e CEP inexistente continuam só como aviso.

### Aviso de sistema fora do ar (CFG-063)
- **Indisponível** é: requisição sem resposta (serviços parados, rede fora, tempo esgotado) ou 502, 503 e 504 **sem** mensagem da API no corpo. O gateway devolve 502 vazio quando o serviço de trás está parado. Requisição cancelada pela própria tela não conta.
- **Mensagem:** "Sistema indisponível no momento. Tente novamente em alguns minutos."
- **Login:** indisponível mostra essa mensagem. "Usuário ou senha inválidos." fica só para a recusa da API (401 e as demais respostas 4xx, como hoje); 429 e usuário inativo não mudam. Outro erro do servidor (500): "Não foi possível entrar agora. Tente novamente em alguns minutos."
- **Demais telas:** `getApiErrorMessage` devolve a mensagem de indisponível no lugar do texto genérico da tela. Erro com mensagem da API continua mostrando a da API.
- O 502 da consulta de CEP tem mensagem própria da API, e a tela de endereço usa o seu aviso amarelo: não mudam. Com o backend parado, o CEP continua só com o aviso amarelo.
- Uma função em `utils/api-error.ts` diz se o erro é de indisponibilidade, para nenhuma tela repetir a regra.
- Fora: sessão. Atualizar a página com o backend parado continua levando ao login.

### Documentação
- `.claude/rules/frontend.md` e `GEMINI.md` (menos de 24.000 bytes): Fornecedores entre as telas prontas, os componentes comuns aos dois cadastros, a regra nova do CEP e a mensagem de sistema fora do ar.

## O que fica de fora

- Qualquer alteração no `Backend/`. Se algo da API impedir um critério, avisar em vez de contornar.
- Empresas (CFG-058), histórico de compras, importação e exportação.
- Acesso pelo celular na rede local: é configuração de ambiente, tratada no teste. Não mudar o `vite.config.ts`.

## Arquivos esperados

- `types/supplier.ts`, `services/suppliers/supplier-service.ts`
- `pages/suppliers/` e o que for extraído de `components/customers/`, `pages/customers/` e `schemas/customer-schema.ts`
- `components/address-contact/AddressesFields.tsx`
- `routes/router.tsx` e `utils/breadcrumb.ts`
- `pages/auth/LoginPage.tsx` e `utils/api-error.ts`

## Critérios de aceite

1. Cadastrar fornecedor físico só com nome e celular; jurídico sem CNPJ é barrado, e com `12.ABC.345/01DE-35` é aceito.
2. Dois fornecedores com o mesmo celular são aceitos; o mesmo celular duas vezes na lista de um deles não.
3. Documento de outro fornecedor: a mensagem aparece no campo do documento.
4. Editar sem mexer em nada preserva observação, contatos e endereços, com os mesmos IDs. Desativar e reativar funciona.
5. A busca acha por nome, razão social, documento e telefone com máscara; os filtros combinam com ela.
6. Botões e rotas respeitam as permissões de fornecedores.
7. CEP com o endereço vazio preenche direto, sem perguntar.
8. CEP com rua, bairro ou cidade preenchidos com outro valor pergunta. "Usar" troca os três; "Manter" não muda nada. Número e complemento ficam iguais nos dois casos.
9. Corrigir um CEP logo depois de outro, sem ter mexido no que veio dele, não pergunta.
10. Clientes continua com o mesmo comportamento, fora a pergunta do CEP.
11. No celular: lista em cartões, formulário em uma coluna e nada rolando de lado, em Fornecedores e em Clientes.
12. Login com os serviços parados, ou só com o `api.auth` parado, mostra "Sistema indisponível"; com senha errada, "Usuário ou senha inválidos."; 429 e usuário inativo como hoje.
13. Lista e cadastro com o backend parado mostram "Sistema indisponível", sem perder o que foi digitado; erros com mensagem da API continuam com ela.

## Verificação

Em `Frontend/`:

```powershell
pnpm build
pnpm lint
```

O uso no navegador é conferido pelo usuário; o Executor informa o que não pôde verificar.

Ao terminar: linhas do COM-001 (frontend), do CFG-062 e do CFG-063 no `PROXIMA_VERSAO.md` e a nota `(frontend implementado, aguardando teste)` nos três itens do `BACKLOG.md`, mantendo `[ ]`.

## Andamento

### Resumo Executor: rodada 1 (26/12/2026)
- **COM-001:** telas de Fornecedores em `/suppliers` (lista, detalhes, cadastro e edição), rotas com permissão e breadcrumb. As telas saíram de Clientes para `components/person/`, sem cópia: cada cadastro só informa rota, permissões, nomes e service, em `person-registry.ts`. Clientes mantém textos e comportamento, fora o CEP.
- **CFG-062:** a consulta que funciona pergunta "Usar este endereço?" quando trocaria logradouro, bairro ou cidade preenchidos com outro valor. "Manter", fechar ou Esc não mudam nada; mudar o CEP ou remover o endereço descarta o resultado.
- **CFG-063:** `isUnavailableError` em `utils/api-error.ts`, usada por `getApiErrorMessage` e pelo login. No login, "Usuário ou senha inválidos." ficou só para 4xx; erro 500 tem mensagem própria.
- **Arquivos novos:** `components/person/` (`PersonListView`, `PersonDetailDrawer`, `PersonForm`, `PersonCreateView`, `PersonEditView`, `person-form-values.ts`, `person-registry.ts`), `pages/suppliers/` (3 páginas), `types/person.ts`, `schemas/person-schema.ts` e `utils/text.ts`. Saíram `components/customers/` e `customer-schema.ts`, movidos para os comuns.
- **Arquivos alterados:** `pages/customers/` (3 páginas), `AddressesFields.tsx`, `LoginPage.tsx`, `api-error.ts`, `router.tsx`, `breadcrumb.ts`, `brazilian-states.ts` (usa a comparação sem acento de `text.ts`), `types/customer.ts`, `types/supplier.ts`, `supplier-service.ts`, `frontend.md`, `GEMINI.md`, `PROXIMA_VERSAO.md`, `BACKLOG.md` e este arquivo.
- **Validação:** `pnpm build` passou; `pnpm lint` com 0 erros e os mesmos 7 avisos em arquivos fora da tarefa. 29 testes temporários de comportamento (jsdom, API simulada, fora do repositório) passaram: os 21 de Clientes, com um deles ajustado à pergunta do CEP, e 8 novos.
- **Não verificado / avisos:**
  - Nada foi visto no navegador nem com a API real: celular, bloqueio das rotas de fornecedores por permissão, serviços realmente parados.
  - **Alcance do CFG-063:** 19 arquivos de outras telas (Usuários, Perfis, Permissões, Empresas, Auditoria, E-mail, Integrações) têm carregamentos com texto fixo ("Erro ao carregar..."), que não passam por `getApiErrorMessage`: neles a mensagem de indisponível ainda não aparece. Não alterei, porque a tarefa define a mudança só dentro dessa função; o PO decide se entra.
  - Com só o `api.auth` parado e a sessão vencida, a renovação falha e a tela vai para o login, perdendo o que foi digitado. É a parte de sessão, fora da tarefa.
  - Se só parte do que veio do CEP anterior foi alterada, o resto é apagado no início da nova consulta, como já era; "Manter o que está" não o traz de volta.

### Resumo Revisor: rodada 1 (26/12/2026): APROVADO
- **COM-001:** de acordo. Lista, detalhes, cadastro e edição usam os componentes de `components/person/`, sem cópia; rotas, `href` do menu, permissões, breadcrumb e contrato da API conferem com o backend.
- **Clientes:** comparado com o código anterior, linha a linha: só mudaram nomes internos e a origem dos textos, que continuam iguais. Mesmo comportamento, fora a pergunta do CEP e o aviso de sistema fora do ar.
- **CFG-062:** de acordo. Pergunta só quando trocaria algo preenchido com outro valor; "Usar" não mexe em número e complemento; "Manter" e Esc não mudam nada; CEP trocado ou endereço removido descartam o resultado; responder não envia o formulário.
- **CFG-063:** de acordo no login (sem resposta, 502 vazio, 503, 500, 401, 400, 429 e usuário inativo) e em `getApiErrorMessage`; 502 com mensagem da API e requisição cancelada não contam como fora do ar.
- **Conferido também:** escopo, `BACKLOG.md` em `[ ]` com as notas, `PROXIMA_VERSAO.md`, `frontend.md` e `GEMINI.md` (18.935 bytes). `pnpm build` passou; `pnpm lint` com 0 erros e os mesmos 7 avisos em arquivos fora da tarefa. Testes próprios fora do repositório (jsdom, API simulada) passaram: 35 do formulário, rodados em Clientes e em Fornecedores, e 18 de listas, permissões, estados de erro e login.
- **Para o PO decidir (não são correções, a tarefa foi seguida):**
  - Outras telas (Usuários, Perfis, Empresas etc.) têm carregamentos com texto fixo e ainda não mostram "Sistema indisponível", como o Executor avisou.
  - Se a pessoa mexeu só na rua que veio de um CEP e troca o CEP, o bairro e a cidade são apagados no início da consulta; "Manter o que está" não os traz de volta. Nada é gravado errado, porque os dois são obrigatórios, mas o nome do botão pode confundir.
- **Para o roteiro do teste do usuário (não verificado no navegador nem com a API real):** celular nos dois cadastros; a pergunta do CEP no celular; dois fornecedores com o mesmo celular; busca por telefone com máscara; rotas de fornecedores sem permissão; login e lista com os serviços parados e só com o `api.auth` parado.

### Resumo PO: rodada 1 (26/12/2026): LIBERADA PARA TESTE
- **Conferido:** resumos e código do CEP, do login, dos erros, das rotas e dos tipos; `PROXIMA_VERSAO.md` e `BACKLOG.md` atualizados. `pnpm build` passou e `pnpm lint` ficou com 0 erros.
- **Decisões sobre os avisos:** as telas com texto fixo de carregamento viraram o CFG-064 no `BACKLOG.md`, fora desta tarefa. O bairro e a cidade apagados quando só a rua do CEP anterior foi alterada ficam como estão, salvo pedido do usuário no teste.
- **Antes de testar:** fechar as janelas dos serviços e rodar o `run_services.bat`, para aplicar a migração 0005. Este roteiro inclui o da `TASK_BACKEND.md`.
- **Roteiro no computador:**
  1. Cadastrar fornecedor físico "J.R. SOUZA" com um celular: fica "J.R. Souza". Cadastrar jurídico sem CNPJ: recusa. Com `12.ABC.345/01DE-35`: aceita.
  2. Cadastrar outro fornecedor com o mesmo celular: aceita. Repetir o celular na lista do mesmo fornecedor: recusa. Repetir o CNPJ: recusa, no campo do documento.
  3. Editar sem mudar nada e conferir; depois alterar contatos e endereços, desativar e reativar.
  4. Buscar por nome, CNPJ e telefone com máscara; usar os filtros; ver detalhes; excluir.
  5. CEP com o endereço vazio: preenche direto. Preencher a rua à mão e digitar um CEP: pergunta. Testar "Manter o que está" e "Usar este endereço"; número e complemento não mudam.
  6. Editar um cliente com endereço e trocar o CEP: também pergunta.
  7. Com um usuário sem as permissões de fornecedores: os botões somem e `/suppliers/create` é bloqueado.
  8. Fechar as janelas dos serviços e tentar entrar: "Sistema indisponível". Com eles no ar e a senha errada: "Usuário ou senha inválidos".
- **Roteiro no celular, em Clientes e em Fornecedores:**
  9. Lista em cartões, com busca, filtros e menu de ações.
  10. Cadastro em uma coluna, nas duas abas, sem nada rolando de lado.
  11. Pergunta do CEP e modal de cadastrar cidade: cabem na tela e os botões funcionam.

### Resumo PO: rodada 1 (26/12/2026): CORREÇÕES DO TESTE
- **Testado pelo usuário e certo:** no celular, Clientes e Fornecedores (listas, filtros, cadastro, alteração e CEP). CFG-062 concluído.
- **T1.1** Na lista de Clientes e de Fornecedores, o contato principal mostra só o telefone ou o e-mail → mostrar também o nome do contato, embaixo e mais fraco, como a razão social na coluna do nome. Vale para a tabela e para o cartão do celular. Sem nome, só o contato, sem linha vazia.
- **T1.2** Ao abrir uma lista (ex.: de Fornecedores direto para Clientes), ela aparece vazia e os dados surgem de repente → na primeira carga, skeleton com o formato das linhas na tabela e dos cartões no celular, sem "Não há dados" nem total "0 registros" antes da resposta.
  - Ao buscar, filtrar, trocar de página ou recarregar depois de excluir, os dados atuais continuam na tela com o indicador por cima, como hoje. Se a lista atual estiver vazia, o skeleton também vale.
  - Fazer no `ResponsiveTable`, para valer em todas as listas (Usuários, Empresas, Perfis, Permissões e Auditoria), sem mudar nada mais nelas. Respeitar `scroll`, árvore de empresas e a altura, para a tela não pular.
  - Se a carga falhar, o skeleton sai e fica o estado vazio, com a mensagem de erro de hoje.
  - Registrar a regra em uma linha no `frontend.md` e no `GEMINI.md`.
- **Fora desta rodada:** Enter e Ctrl + Enter (CFG-065), toast (CFG-066), menu do celular (CFG-067) e logo (CFG-068) são outra tarefa.

### Resumo Executor: rodada 2 (26/12/2026)
- **T1.1:** corrigido. O contato principal mostra o nome do contato embaixo, menor e mais fraco, na tabela e no cartão, em Clientes e em Fornecedores. Sem nome, só o contato, sem linha vazia.
- **T1.2:** corrigido no `ResponsiveTable`, para todas as listas. Carregando com a lista vazia, aparece o skeleton: na tabela, as mesmas colunas, com `scroll`; no celular, cartões com as partes que a tela descreve. Sem "Não há dados" nem total antes da resposta. Com dados na tela, eles continuam, com o indicador por cima. Se a carga falhar, fica o estado vazio com a mensagem de erro de hoje.
  - **Altura:** tantas linhas quanto o tamanho da página (5 nas listas sem paginação: Empresas e Perfis), com o espaço do pé reservado. A propriedade nova `twoLineRows` dá a altura de linhas com dois textos; por isso há uma linha a mais em `UsersListPage.tsx`, sem outra mudança nas demais listas.
- **Arquivos alterados:** `components/common/ResponsiveTable.tsx`, `components/person/PersonListView.tsx`, `pages/users/UsersListPage.tsx`, `frontend.md`, `GEMINI.md`, `PROXIMA_VERSAO.md` (linha do COM-001 frontend) e este arquivo. A nota do `BACKLOG.md` continua a mesma.
- **Validação:** `pnpm build` passou; `pnpm lint` com 0 erros e os mesmos 7 avisos em arquivos fora da tarefa. Os 34 testes temporários (jsdom, API simulada, fora do repositório) passaram: os 29 da rodada 1 e 5 novos, de skeleton na tabela, nos cartões e em Empresas, busca com e sem dados na tela, falha da carga e nome do contato. Um dos novos falhou na primeira execução por verificar o indicador antes de a tela redesenhar; ajustei o teste, não o código.
- **Não verificado / avisos:**
  - Nada foi visto no navegador: aparência do skeleton nos temas claro e escuro e se a troca pelos dados fica suave.
  - Se vierem menos registros do que as linhas do skeleton (ex.: 2 fornecedores), a lista encolhe quando os dados chegam: a quantidade só é conhecida na resposta.

### Resumo Revisor: rodada 2 (26/12/2026): APROVADO
- **T1.1:** resolvido. O nome do contato principal aparece embaixo e mais fraco, na tabela e no cartão, em Clientes e em Fornecedores. Sem nome, só o contato, sem linha vazia; sem contato, "—", como antes.
- **T1.2:** resolvido no `ResponsiveTable`. Na primeira carga, ou carregando com a lista vazia, aparece o skeleton, sem "Não há dados" nem total. Com dados na tela, eles continuam, com o indicador por cima. Se a carga falhar, fica o estado vazio, com a mensagem de erro de hoje.
- **Outras listas:** Empresas, Perfis, Permissões e Auditoria não tiveram o código alterado; Usuários só recebeu `twoLineRows`. Nas cinco, colunas, dados e busca seguem iguais; a árvore de Empresas abre expandida, e a busca local de Empresas e Perfis não aciona o skeleton.
- **Conferido também:** escopo, regra no `frontend.md` e no `GEMINI.md` (19.092 bytes), `PROXIMA_VERSAO.md` e `BACKLOG.md`. `pnpm build` passou; `pnpm lint` com 0 erros e os mesmos 7 avisos em arquivos fora da tarefa.
- **Testes próprios fora do repositório (jsdom, API simulada):** 111 verificações novas passaram, nas 7 listas, em tabela e em cartões. 15 falharam na primeira execução por erro do meu teste (procurava o indicador antes de a tela redesenhar e esperava "0 registros" na tabela vazia, que o antd já não mostrava antes); corrigi o teste, não o código. Os da rodada 1 foram repetidos e passaram: 35 em cada cadastro e 18 de listas, permissões e login.
- **Aviso, sem correção pedida:** a altura do skeleton é uma estimativa (tamanho da página e, em Clientes, Fornecedores e Usuários, linhas de dois textos). Com poucos registros, ou com linhas de um texto só, a lista encolhe um pouco quando os dados chegam.
- **Para o teste do usuário (não verificado no navegador):** abrir Fornecedores e ir direto para Clientes, no computador e no celular; aparência do skeleton nos temas claro e escuro; se a troca pelos dados fica suave; nome do contato na tabela e no cartão; e uma passada rápida por Usuários, Empresas, Perfis, Permissões e Auditoria.

### Resumo PO: rodada 2 (26/12/2026): LIBERADA PARA TESTE
- **Conferido:** resumos e código do T1.1 e do T1.2. `pnpm build` passou e `pnpm lint` ficou com 0 erros.
- **Rodada 1:** o usuário confirmou em 26/12/2026 que todo o roteiro do computador e do celular passou. CFG-063 concluído. Falta só o que mudou nesta rodada.
- **Roteiro, no computador e no celular:**
  1. Ir de Fornecedores direto para Clientes: aparece o skeleton e depois os dados, sem lista vazia no meio.
  2. Contato com nome mostra o nome embaixo; sem nome, só o contato.
  3. Buscar e trocar de página: os dados atuais continuam na tela até chegarem os novos.
  4. Abrir Usuários, Empresas, Perfis, Permissões e Auditoria; ver o skeleton nos temas claro e escuro.
- **Aceito:** com poucos registros, a lista encolhe quando os dados chegam, porque a quantidade só é conhecida na resposta.

### Resumo PO: rodada 2 (26/12/2026): CONCLUÍDA
- Testada e aprovada pelo usuário em 26/12/2026.
