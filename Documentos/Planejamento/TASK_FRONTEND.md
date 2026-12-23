# Tarefa de frontend: tela de Clientes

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
5. **Endereços:** opcionais. A cidade vem **sempre** da consulta de CEP (não há lista de cidades).
6. **Sem parte fiscal** e sem documentos extras (IE, IM, RG).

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
- **Física:** Nome (`first_name`), Sobrenome (`last_name`), CPF. **Jurídica:** Nome fantasia (`first_name`), Razão social (`company_name`), CNPJ.
- Ao trocar o tipo, limpar o documento e o campo que deixou de existir (`last_name` ou `company_name`), sem perder o nome, os contatos e os endereços. No envio, o campo do outro tipo vai vazio.
- **Contatos:** tipo (Celular/WhatsApp, Telefone fixo, E-mail), contato, nome da pessoa (opcional) e principal. O cadastro abre com um celular em branco. Botão de adicionar; remover fica desabilitado quando há só um. Trocar o tipo limpa o valor.
- **Endereços:** CEP, logradouro, número, complemento, bairro, cidade/UF (somente leitura) e principal. O cadastro abre sem endereço.
- **Principal:** sempre exatamente um em cada lista. Marcar um desmarca os outros; ao remover o principal, o primeiro que sobrar assume.
- No `useFieldArray`, usar um `keyName` diferente de `id`: o padrão sobrescreve o `id` do banco, e a edição recriaria os itens em vez de atualizá-los.
- Na edição, enviar sempre as duas listas completas, com o `id` dos itens existentes. Lista de endereços vazia remove todos.

### Consulta de CEP
- Ao completar 8 dígitos, chamar `GET /cep/:cep` e preencher logradouro, bairro, cidade e UF, com indicação de carregamento no campo.
- Logradouro e bairro continuam editáveis. Se voltarem vazios (cidade de CEP único), o usuário preenche.
- Mudar o CEP limpa a cidade até a nova resposta. Ignorar resposta atrasada de um CEP que já foi trocado.
- Ao abrir a edição, não consultar o CEP já gravado.
- CEP inexistente: erro no campo. Consulta indisponível (502): mensagem **própria** no campo, com botão de tentar de novo, orientando a remover o endereço e salvar sem ele se continuar fora do ar. Não usar o texto da API, que sugere preencher à mão, porque sem a consulta não há cidade para gravar.

### Validação e erros
- Zod igual ao backend: nome obrigatório, de 3 a 100; sobrenome vazio ou de 3 a 100; razão social até 100; observação até 255; nome do contato até 100; e-mail até 100; logradouro 150; número 20; bairro 100; complemento 100.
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
4. Digitar um CEP preenche o endereço; CEP inexistente e consulta fora do ar mostram a orientação no campo.
5. Editar sem mexer em nada preserva observação, contatos e endereços, com os mesmos IDs.
6. Na edição, adicionar, alterar e remover contatos e endereços; desativar e reativar o cliente.
7. Trocar de física para jurídica na edição, informando o CNPJ.
8. Busca acha por nome, documento e telefone com máscara; os filtros combinam com a busca e voltam à página 1.
9. Botões e rotas respeitam as permissões.
10. No celular: lista em cartões, formulário em uma coluna e nada rolando de lado na página.

## Verificação

Em `Frontend/`:

```powershell
pnpm build
pnpm lint
```

Os critérios de uso são conferidos pelo usuário no navegador; o Executor informa o que não pôde verificar.

Ao terminar: acrescentar a linha do VND-001 (frontend) no `PROXIMA_VERSAO.md` e a nota `(frontend implementado, aguardando teste)` em VND-001 e CFG-040 no `BACKLOG.md`, mantendo `[ ]`.
