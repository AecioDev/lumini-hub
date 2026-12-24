# Tarefa de frontend: tela de Clientes

- **Situação:** Concluída (rodada 3)
- **IDs:** VND-001 (frontend) e CFG-040 (uso da consulta de CEP na tela)
- **Escrita em:** 23/12/2026
- **Áreas:** `.claude/rules/frontend.md`
- **Depende de:** backend já implementado, revisado e commitado (`f12f81a`). Contrato da API: `Backend/microservices/api.core/internal/domain/` (`customer.go`, `contact.go`, `address.go`) e o Swagger

## Objetivo

Entregar as telas de Clientes: lista com busca e filtros, detalhes, cadastro e edição em página inteira, com contatos, endereços e preenchimento pelo CEP.

## Decisões fechadas

1. **Rota:** `/customers`, a mesma dos dois itens "Clientes" do menu. Cadastro em `/customers/create` e edição em `/customers/:id/edit`.
2. **Permissões:** `customers.view`, `customers.create`, `customers.edit` e `customers.delete`, já existentes.
3. **Tipo de pessoa:** física é o padrão. CPF opcional na física; CNPJ obrigatório na jurídica, com números ou letras.
4. **Contatos:** pelo menos um. Celular único entre clientes; telefone fixo e e-mail podem repetir.
5. **Endereços:** opcionais. O CEP é só um auxílio: a cidade pode ser escolhida na lista ou cadastrada na hora (mudado em 23/12/2026, no teste do usuário; ver T2.1 a T2.4).
6. **Nome:** na pessoa física, um campo só, "Nome completo" (mudado em 23/12/2026, no teste do usuário; ver T2.5 e T2.6).
7. **Sem parte fiscal** e sem documentos extras (IE, IM, RG).

## O que entra

### Lista (`/customers`)
- Mesmo desenho de `UsersListPage`: `PageHeader`, `ListToolbar`, `ResponsiveTable`, `FilterDrawer`, busca e paginação no servidor por `POST /customers/filter`.
- Busca única (campo `search`): nome, razão social, documento ou contato, com ou sem máscara.
- Filtros: tipo de pessoa e status.
- Colunas: ID, Cliente (nome e, na jurídica, a razão social embaixo), Tipo, CPF/CNPJ com máscara, Contato principal com máscara, Cidade/UF do endereço principal, Status, Ações. Campo vazio mostra "—".
- Cartão no celular: nome, documento, contato principal, tipo, status e o menu de ações.
- Ações: ver detalhes, editar e excluir, conforme a permissão. A confirmação de excluir avisa que contatos e endereços também saem. Se a exclusão esvaziar a última página, voltar para a anterior.

### Detalhes
- Gaveta no modelo de `UserDetailDrawer`: dados, observação, contatos e endereços, com o principal identificado e as máscaras aplicadas.
- Não mostrar quem criou ou alterou: a API devolve só o ID do usuário.

### Formulário (um componente só para criar e editar)
- `react-hook-form` + Zod, `FormField` com `stacked` em todos os campos, em duas abas:
  - **Dados e contatos:** tipo de pessoa, documento, nomes, observação, ativo (só na edição: todo cliente nasce ativo) e a lista de contatos.
  - **Endereços:** a lista de endereços.
- **Física:** Nome completo (`first_name` + `last_name`, ver T2.5), CPF. **Jurídica:** Nome fantasia (`first_name`), Razão social (`company_name`), CNPJ.
- Ao trocar o tipo, limpar o documento e o campo que deixou de existir (`last_name` ou `company_name`), sem perder o nome, os contatos e os endereços. No envio, o campo do outro tipo vai vazio.
- **Contatos:** tipo (Celular/WhatsApp, Telefone fixo, E-mail), contato, nome da pessoa (opcional) e principal. O cadastro abre com um celular em branco. Botão de adicionar; remover fica desabilitado quando há só um. Trocar o tipo limpa o valor.
- **Endereços:** CEP, logradouro, número, complemento, bairro, cidade/UF (ver T2.2) e principal. O cadastro abre sem endereço.
- **Principal:** sempre exatamente um em cada lista. Marcar um desmarca os outros; ao remover o principal, o primeiro que sobrar assume.
- No `useFieldArray`, usar um `keyName` diferente de `id`: o padrão sobrescreve o `id` do banco, e a edição recriaria os itens em vez de atualizá-los.
- Na edição, enviar sempre as duas listas completas, com o `id` dos itens existentes. Lista de endereços vazia remove todos.

### Consulta de CEP

> Os itens abaixo sobre limpar a cidade, CEP inexistente e consulta indisponível foram **substituídos** por T2.1 a T2.4, no andamento.

- Ao completar 8 dígitos, chamar `GET /cep/:cep` e preencher logradouro, bairro, cidade e UF, com indicação de carregamento no campo.
- Logradouro e bairro continuam editáveis. Se voltarem vazios (cidade de CEP único), o usuário preenche.
- Mudar o CEP limpa a cidade até a nova resposta. Ignorar resposta atrasada de um CEP que já foi trocado.
- Ao abrir a edição, não consultar o CEP já gravado.
- CEP inexistente: erro no campo. Consulta indisponível (502): mensagem **própria** no campo, com botão de tentar de novo, orientando a remover o endereço e salvar sem ele se continuar fora do ar. Não usar o texto da API, que sugere preencher à mão, porque sem a consulta não há cidade para gravar.

### Validação e erros
- Zod igual ao backend: nome conforme T2.5; razão social até 100; observação até 255; nome do contato até 100; e-mail até 100; logradouro 150; número 20; bairro 100; complemento 100.
- CPF e CNPJ conferidos com dígito verificador na tela, pelo mesmo algoritmo de `Backend/common/utils/document.go`. Celular com 11 dígitos, fixo com 10, CEP com 8. Mesmo celular repetido na lista é erro no segundo item.
- Erros da API vêm em `fieldErrors` com o caminho do item (`contacts.0.contact`, `addresses.1.street`, `document_number`): marcar o campo certo, abrir a aba dele e avisar. Erro sem campo correspondente na tela aparece na notificação, com a mensagem da API.
- O mesmo vale para erro do Zod em aba que não está aberta.

### Máscaras (`utils/masks.ts`)
- `maskCNPJ` passa a aceitar letras (em maiúsculas), com os 2 últimos caracteres só numéricos; `maskDocument` acompanha, sem mudar o resultado para documentos só com números (é usada no certificado da empresa).
- Nova `maskCEP`. Atualizar o comentário do topo do arquivo, que diz que só dígitos vão para o backend.
- Enviar tudo sem máscara: só dígitos em CPF, telefone e CEP; CNPJ sem pontuação e em maiúsculas.

## O que fica de fora

- Qualquer alteração no `Backend/`. Se algo da API impedir um critério, avisar em vez de contornar.
- Telas de Empresas (CFG-058) e de Fornecedores (COM-001).
- Histórico de vendas, limite de crédito, importação e exportação.

## Arquivos esperados

- `types/customer.ts` e `types/address-contact.ts`: alinhar ao backend (`contacts`, `addresses`, `notes`, `person_type` na edição, `search`, `is_primary`, `complement`, `city.uf`, tipos `PHONE`/`MOBILE`/`EMAIL`, retorno do CEP)
- `services/customers/customer-service.ts` e um service novo de CEP
- `schemas/customer-schema.ts`
- `utils/masks.ts`, validação de CPF/CNPJ em `utils/` e `utils/breadcrumb.ts` ("Novo Cliente", "Editar Cliente")
- `pages/customers/`: lista, cadastro e edição
- `components/customers/`: gaveta de detalhes e `forms/`
- `routes/router.tsx`

Componentes de contatos, endereços e CEP não devem depender do cliente: a tela de Fornecedores vai reaproveitá-los.

## Critérios de aceite

1. Cadastrar pessoa física só com nome e celular.
2. Pessoa jurídica sem CNPJ é barrada na tela; com `12.ABC.345/01DE-35` passa e é gravada sem pontuação.
3. Celular de outro cliente: a mensagem com o nome do dono aparece no contato certo.
4. Digitar um CEP preenche o endereço; CEP inexistente ou consulta fora do ar mostram um aviso e **não impedem** preencher tudo à mão e salvar.
5. Editar sem mexer em nada preserva observação, contatos e endereços, com os mesmos IDs.
6. Na edição, adicionar, alterar e remover contatos e endereços; desativar e reativar o cliente.
7. Trocar de física para jurídica na edição, informando o CNPJ.
8. Busca acha por nome, documento e telefone com máscara; os filtros combinam com a busca e voltam à página 1.
9. Botões e rotas respeitam as permissões.
10. No celular: lista em cartões, formulário em uma coluna e nada rolando de lado na página.
11. "Ana Maria de Souza" digitado num campo só é gravado como "Ana" + "Maria de Souza" e volta inteiro na edição, na lista e nos detalhes.

## Verificação

Em `Frontend/`:

```powershell
pnpm build
pnpm lint
```

Os critérios de uso são conferidos pelo usuário no navegador; o Executor informa o que não pôde verificar.

Ao terminar: acrescentar a linha do VND-001 (frontend) no `PROXIMA_VERSAO.md` e a nota `(frontend implementado, aguardando teste)` em VND-001 e CFG-040 no `BACKLOG.md`, mantendo `[ ]`.

## Andamento

### Resumo Revisor: rodada 1 (23/12/2026): CORREÇÕES
- **Conferido:** escopo, contrato com o backend (campos, tamanhos, `fieldErrors` por item, IDs preservados na edição, 404 e 502 do CEP), permissões, padrões de lista e formulário, CPF/CNPJ e máscaras (`12.ABC.345/01DE-35` aceito; máscara de documentos numéricos igual à anterior). `pnpm build` passou; `pnpm lint` com 0 erros e 7 avisos, todos em arquivos fora da tarefa. Sem `Resumo Executor` nesta rodada (a regra é posterior à implementação).
- **R1.1** `Frontend/src/components/address-contact/ContactsFields.tsx:36` (`removeAt`): depois de tentar salvar com dois celulares iguais, remover o primeiro deixa a mensagem "Este celular está repetido" no que sobrou, até editar o campo ou salvar de novo (constatado pela leitura do código) → depois do `remove(index)`, conferir de novo os contatos restantes com erro do tipo `custom`, usando os índices novos e preservando os erros vindos da API (`server`).
- **R1.2** `Frontend/src/components/address-contact/AddressesFields.tsx:146`: com a consulta fora do ar, o botão "Tentar de novo" divide com o CEP uma coluna de cerca de 150 px (janela a partir de 992 px, menu aberto) e o CEP fica ilegível até perto de 1.250 px (estimado pelas larguras, não visto na tela) → botão só com ícone, com `aria-label` e dica "Tentar de novo", ou botão abaixo do campo, sem tirar o foco do campo.
- **R1.3** Documentação do padrão: `.claude/rules/frontend.md:32` lista só Usuários e Empresas como telas prontas, e o `CLAUDE.md` ("Campos com máscara") ainda manda criar um helper de máscara → incluir Clientes no `frontend.md`, citar `MaskedInput`, `utils/document.ts` e os componentes de `components/address-contact/` como o que reaproveitar, e refletir o mesmo no `GEMINI.md`.
- **Não verificado:** critérios de uso no navegador, principalmente o celular e a consulta de CEP fora do ar.

### Resumo Executor: rodada 2 (23/12/2026)
- **Rodada 1, em resumo (não tinha sido gravada aqui):** telas de Clientes em `/customers` (lista com busca, filtros e cartões, gaveta de detalhes, cadastro e edição num formulário só, em duas abas); contatos, endereços e consulta de CEP em componentes que não dependem do cliente; schemas Zod, validação de CPF/CNPJ, máscaras (CNPJ com letras e CEP), rotas e breadcrumb. `PROXIMA_VERSAO.md` e `BACKLOG.md` atualizados.
- **R1.1:** corrigido. Ao remover um contato, os restantes com erro `custom` são conferidos de novo, já nas posições novas; os erros `server` ficam. A mesma função (`recheckContacts`) atende também a alteração de contato e de tipo.
- **R1.2:** corrigido. "Tentar de novo" virou botão só com ícone, com `aria-label` e dica; a estrutura do campo não muda, então o foco se mantém enquanto se digita. A largura não foi vista na tela.
- **R1.3:** corrigido. `frontend.md` inclui Clientes e o que reaproveitar (`MaskedInput`, `utils/document.ts`, `components/address-contact/`, `keyName`); `CLAUDE.md` e `GEMINI.md` acompanham (`GEMINI.md` com 16.782 bytes).
- **Arquivos alterados nesta rodada:** `ContactsFields.tsx`, `AddressesFields.tsx`, `.claude/rules/frontend.md`, `CLAUDE.md`, `GEMINI.md` e este arquivo.
- **Validação:** `pnpm build` passou; `pnpm lint` com 0 erros e os mesmos 7 avisos em arquivos fora da tarefa. 14 testes temporários de comportamento (jsdom, API simulada, fora do repositório) passaram, incluindo um novo para o R1.1.
- **Não verificado / avisos:** uso no navegador com a API real, principalmente celular, larguras do campo de CEP, filtros da gaveta, desativar/reativar e bloqueio das rotas por permissão. Cliente antigo sem principal marcado abre a edição com o primeiro como principal, e isso é gravado ao salvar. A linha do `PROXIMA_VERSAO.md` e as notas do `BACKLOG.md` continuam valendo, sem mudança.

### Resumo Revisor: rodada 2 (23/12/2026): APROVADO
- **R1.1:** resolvido. Testado com o componente e o schema reais, fora do repositório (jsdom): a mensagem some ao remover o celular repetido, continua quando ainda há repetição, o erro da API acompanha o contato na nova posição e sempre sobra um principal.
- **R1.2:** resolvido no código: botão só com ícone, `aria-label` e dica, sem mudar a estrutura do campo. Largura não vista na tela.
- **R1.3:** resolvido. `frontend.md`, `CLAUDE.md` e `GEMINI.md` (16.782 bytes) descrevem o que existe no código.
- **Conferido:** só o que a correção alterou; nada fora do escopo. `pnpm build` passou; `pnpm lint` com 0 erros e os mesmos 7 avisos em arquivos fora da tarefa.
- **Para o roteiro do teste do usuário (não verificado no navegador):** celular; CEP fora do ar, com a janela entre 992 e 1.250 px; filtros da gaveta; desativar e reativar; rotas sem permissão; edição de cliente antigo sem contato ou endereço principal (o primeiro é marcado e isso é gravado ao salvar).

### Resumo PO: rodada 2 (23/12/2026): LIBERADA PARA TESTE
- **Conferido:** R1.1 a R1.3 resolvidos e aprovados; `PROXIMA_VERSAO.md` e `BACKLOG.md` com as duas áreas. Backend em commit (`f12f81a`); frontend ainda sem commit.
- **Antes de testar:** reiniciar o backend, para aplicar a migração 0003 e as rotas novas.
- **Roteiro do teste:**
  1. Cadastrar pessoa física só com nome e celular. Tentar sem nenhum contato: deve recusar.
  2. Cadastrar outro cliente com o mesmo celular: a mensagem no contato mostra de quem ele é. Com o mesmo telefone fixo ou e-mail: deve aceitar.
  3. Cadastrar pessoa jurídica sem CNPJ: deve recusar. Com `12.ABC.345/01DE-35`: deve aceitar.
  4. Em Endereços, digitar um CEP válido (preenche rua, bairro e cidade) e um inexistente (avisa no campo).
  5. CEP fora do ar: com a tela aberta, desligar a internet e digitar um CEP. Aparecem o aviso e o botão de tentar de novo; conferir se o CEP continua legível com a janela entre 992 e 1.250 px. Religar e tentar de novo.
  6. Editar e salvar sem mudar nada: observação, contatos e endereços continuam iguais. Depois adicionar, alterar e remover itens e trocar o principal.
  7. Mudar uma pessoa física para jurídica, informando o CNPJ. Desativar e reativar um cliente.
  8. Na lista: buscar por nome, documento e telefone com máscara; usar os filtros de tipo e status; ver detalhes.
  9. Excluir um cliente e cadastrar outro com o celular dele: deve aceitar.
  10. Com um usuário sem permissão de criar, editar e excluir: os botões somem, e abrir `/customers/create` direto pelo endereço é bloqueado.
  11. No celular: lista em cartões, formulário em uma coluna e nada rolando de lado.

### Resumo PO: rodada 2 (23/12/2026): CORREÇÕES DO TESTE (parcial, o usuário continua testando)
- **Quando começar:** só depois que o usuário encerrar o teste e o backend das cidades (`TASK_BACKEND.md`, CFG-040) estiver aprovado e em commit. Até lá, a situação continua `Aguardando teste do usuário`.
- **Origem:** com a consulta de CEP fora do ar, a tela impede gravar o endereço. O Executor seguiu a tarefa; o escopo mudou por decisão do usuário.
- **T2.1** CEP que não responde ou não existe bloqueia o endereço → vira só um aviso (não um erro do campo), com o botão de tentar de novo, dizendo que dá para preencher à mão. O CEP continua obrigatório, com 8 números. Uma consulta que falha não apaga o que foi digitado; apaga apenas o que tinha vindo da consulta de um CEP anterior. Uma consulta que funciona preenche logradouro, bairro e cidade, sem trocar por vazio o que foi digitado.
- **T2.2** Cidade/UF é somente leitura → `Select` com busca no servidor (`POST /cities/filter`, com espera na digitação), mostrando "Cidade/UF". O CEP seleciona a cidade sozinho, e o usuário pode trocar. Na edição, a cidade gravada aparece sem precisar buscar. Sem cidade, a mensagem é "Selecione a cidade".
- **T2.3** Não há como cadastrar cidade → botão `+` ao lado do select (com `aria-label`), que abre um **modal** com cidade, estado (lista fixa das 27 UFs, com busca) e código IBGE (opcional, 7 números). O nome começa com o texto que estava na busca. Ao salvar (`POST /cities`), fecha e seleciona a cidade; se ela já existia, a API devolve a existente e ela é selecionada. Erros da API aparecem no campo. O modal não pode enviar nem perder o formulário do cadastro: ele fica dentro do `form` do cliente, e o envio se propaga mesmo pelo portal do antd.
- **T2.4** Registrar a exceção em `.claude/rules/frontend.md` e no `GEMINI.md`: modal de formulário só para **cadastro rápido de apoio**, com poucos campos, aberto de dentro de outro formulário (como a cidade). O CRUD das entidades continua em página inteira.
- O componente de cidade fica em `components/address-contact/` ou `components/common/`, sem depender do cliente.

### Resumo PO: rodada 2 (23/12/2026): CORREÇÕES DO TESTE (final)
- **Teste encerrado pelo usuário.** O restante do roteiro passou; ficam para corrigir T2.1 a T2.4, acima, e os dois itens abaixo. A rodada 3 começa quando o backend de cidades e nomes estiver aprovado e em commit.
- **T2.5** Nome e Sobrenome em dois campos → um campo só, **Nome completo**, na pessoa física. No envio, separar no primeiro espaço: a primeira palavra vai em `first_name` e o resto em `last_name` (vazio se houver uma palavra só). Na edição, juntar os dois. Tirar antes os espaços das pontas e repetidos.
  - Validação: obrigatório, pelo menos 3 letras no total, primeira palavra até 100 e o restante até 100.
  - Erro da API em `first_name` ou `last_name` marca o campo único.
  - Pessoa jurídica continua com Nome fantasia (`first_name`, inteiro, sem separar) e Razão social. Ao trocar o tipo, o texto digitado no nome é mantido.
  - A gaveta de detalhes mostra "Nome completo" numa linha só. A lista já junta os dois.
  - Separar e juntar ficam em funções de `utils/`, para a tela de Fornecedores reaproveitar.
- **T2.6** Formato dos nomes → quem ajusta ("Maria da Silva") é o backend, ao salvar. A tela **não** repete a regra: só mostra o que a API devolve, inclusive a cidade cadastrada no modal (T2.3).
- **Documentação:** registrar em `.claude/rules/frontend.md` e no `GEMINI.md` que pessoa física usa um campo só de nome, com as funções de `utils/`.

### Resumo Executor: rodada 3 (23/12/2026)
- **T2.1:** corrigido. CEP inexistente ou consulta fora do ar viram aviso (amarelo), com o botão de tentar de novo, e não impedem salvar. A falha mantém o que foi digitado e apaga só o que veio do CEP anterior; isso é apagado já no início da nova consulta, para não gravar o CEP novo com o endereço antigo. O sucesso não troca o digitado por vazio.
- **T2.2:** corrigido. `CitySelect`: busca no servidor com espera na digitação, "Cidade/UF", seleção pelo CEP ou pelo usuário, e a cidade gravada aparece na edição sem buscar. Sem cidade: "Selecione a cidade".
- **T2.3:** corrigido. Botão `+` abre o `CityCreateModal` (cidade, estado e código IBGE opcional), começando com o texto da busca. Ao salvar, seleciona a cidade devolvida pela API, nova ou já existente. Erros da API aparecem no campo; salvar a cidade não envia nem perde o cadastro do cliente.
- **T2.4:** corrigido. Exceção do modal em `frontend.md` e `GEMINI.md`.
- **T2.5:** corrigido. Campo único "Nome completo", com `splitFullName` e `joinFullName` em `utils/person-name.ts`, usados no formulário, na lista e nos detalhes. Erro da API em `first_name` ou `last_name` marca o campo único. Regra documentada em `frontend.md` e `GEMINI.md`.
- **T2.6:** atendido. A tela não formata nomes; mostra o que a API devolve.
- **Arquivos novos:** `components/address-contact/CitySelect.tsx` e `CityCreateModal.tsx`, `services/cities/city-service.ts`, `schemas/city-schema.ts`, `utils/person-name.ts`, `utils/brazilian-states.ts`.
- **Arquivos alterados:** `AddressesFields.tsx`, `FormField.tsx` (propriedade opcional `warning`; as outras telas não mudam), `CustomerForm.tsx`, `customer-form-values.ts`, `CustomerDetailDrawer.tsx`, `CustomersListPage.tsx`, `customer-schema.ts`, `address-contact-schema.ts`, `types/address-contact.ts`, `frontend.md`, `GEMINI.md`, `PROXIMA_VERSAO.md`, `BACKLOG.md` e este arquivo.
- **Validação:** `pnpm build` passou; `pnpm lint` com 0 erros e os mesmos 7 avisos em arquivos fora da tarefa. 21 testes temporários de comportamento (jsdom, API simulada, fora do repositório) passaram, 7 deles novos.
- **Não verificado / avisos:**
  - Nada foi visto no navegador nem com a API real; conferir a largura do campo de cidade com o `+` entre 992 e 1.250 px e o modal no celular.
  - Na edição, o endereço já gravado conta como digitado: trocar o CEP por um que falhe mantém a rua, o bairro e a cidade antigos, com o aviso.
  - Quando a consulta funciona, o logradouro e o bairro que ela trouxer substituem o que foi digitado.
  - Cliente antigo com nome composto em `first_name` ("Ana Maria" + "Souza") passa a "Ana" + "Maria Souza" ao ser salvo; o nome completo não muda.

### Resumo Revisor: rodada 3 (23/12/2026): APROVADO
- **T2.1:** resolvido. CEP inexistente ou fora do ar só avisa, com o botão de tentar de novo, e o endereço é salvo. A falha apaga só o que veio do CEP anterior; o que foi digitado e a cidade escolhida ficam.
- **T2.2:** resolvido. A cidade é buscada no servidor, selecionada pelo CEP ou pelo usuário, e a gravada aparece na edição. Sem cidade: "Selecione a cidade".
- **T2.3:** resolvido. O modal começa com o texto da busca, mostra o erro da API no campo e seleciona a cidade devolvida; salvar a cidade não envia nem perde o cadastro do cliente.
- **T2.4:** resolvido em `frontend.md` e `GEMINI.md` (17.788 bytes).
- **T2.5:** resolvido. "Ana Maria de Souza" vai como "Ana" + "Maria de Souza" e volta inteiro no formulário, na lista e nos detalhes; o nome fantasia vai inteiro; erro da API em `last_name` marca o campo único.
- **T2.6:** atendido. A tela não formata nomes.
- **Conferido:** só o que a rodada alterou, e o contrato de `/cities` com o backend; nada fora do escopo. `BACKLOG.md` continua `[ ]` e `PROXIMA_VERSAO.md` está atualizado. `pnpm build` passou; `pnpm lint` com 0 erros e os mesmos 7 avisos em arquivos fora da tarefa. 22 verificações com o formulário real e a API simulada (jsdom, fora do repositório) passaram.
- **Para o roteiro do teste do usuário (não verificado no navegador nem com a API real):** largura do campo de cidade com o `+` entre 992 e 1.250 px; modal no celular; cadastrar uma cidade que já existe; na edição, trocar o CEP por um que falhe mantém rua, bairro e cidade antigos, com o aviso.

### Resumo PO: rodada 3 (23/12/2026): LIBERADA PARA TESTE
- **Conferido:** T2.1 a T2.6 no código e no `Resumo Revisor`; `PROXIMA_VERSAO.md` e `BACKLOG.md` atualizados. `pnpm build` passou e `pnpm lint` ficou com 0 erros.
- **Antes de testar:** reiniciar o backend, para aplicar a migração 0004 e as rotas de cidades. Este roteiro já inclui o da `TASK_BACKEND.md`.
- **Roteiro do teste:**
  1. Cadastrar pessoa física "ANA MARIA DE SOUZA" num campo só: na lista, nos detalhes e na edição aparece "Ana Maria de Souza".
  2. Cadastrar pessoa jurídica "JBS COMERCIAL LTDA": fica igual ao digitado.
  3. Com um CEP válido: preenche rua, bairro e cidade.
  4. Com um CEP inexistente e com a internet desligada: aparece só um aviso amarelo. Preencher à mão, escolher a cidade na lista e salvar.
  5. Buscar uma cidade que não existe, clicar no `+` (o nome já vem preenchido), escolher o estado e salvar: ela fica selecionada, e o que estava digitado no cliente continua lá.
  6. Cadastrar de novo a mesma cidade, sem acento ou em maiúsculas: é selecionada a que já existe.
  7. Consultar um CEP dessa cidade: ela continua uma só na lista.
  8. Editar um cliente com endereço: a cidade aparece sem buscar. Trocar o CEP por um inexistente mantém o endereço, com o aviso.
  9. Conferir a largura do campo de cidade com o `+`, com a janela entre 992 e 1.250 px, e o modal da cidade no celular.

### Resumo PO: rodada 3 (23/12/2026): CONCLUÍDA
- Testada e aprovada pelo usuário em 23/12/2026, no computador.
- **Fica para depois, por decisão do usuário:** conferir no celular a tela de Clientes e o modal da cidade, junto com o teste da tela de Fornecedores (COM-001).
- **Pedido novo do teste:** o CEP não deve sobrescrever sozinho o que já foi preenchido. Virou o CFG-062, a fazer junto com a tela de Fornecedores, que usa o mesmo componente.
