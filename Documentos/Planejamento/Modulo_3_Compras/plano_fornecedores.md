# Fornecedores: tarefa de backend já escrita (na fila)

Escopo aprovado pelo usuário em 23/12/2026. Vira o `TASK_BACKEND.md` quando a tarefa de cidades (CFG-040) for concluída. Antes de liberar, o PO confere se o código comum a Clientes mudou.

- **Sprint:** 1
- **Situação:** na fila, ainda não liberada para o Executor
- **IDs:** COM-001 (backend) e CFG-040 (`person_type` do fornecedor)
- **Escrita em:** 23/12/2026
- **Áreas:** `.claude/rules/backend.md` e `.claude/rules/banco.md`
- **Depende de:** backend de Clientes, em commit (`f12f81a`). A tela é outra tarefa, escrita depois

## Objetivo

Deixar a API de fornecedores com os mesmos recursos da de clientes: contatos e endereços gravados junto, documento conferido e busca única. A única diferença de regra é o celular, que pode repetir.

## Decisões fechadas

1. **Empresas:** fornecedor compartilhado por todas; sem `company_id` e sem tabela de vínculo.
2. **Obrigatórios:** `first_name` e pelo menos um contato.
3. **Tipo de pessoa:** física com CPF opcional; jurídica com CNPJ obrigatório, com números ou letras. Na jurídica, `first_name` é o nome fantasia e `company_name`, a razão social (opcional).
4. **Contatos e endereços:** vários, com um principal em cada lista. Endereço é opcional.
5. **Celular:** pode repetir entre fornecedores (um representante atende várias marcas) e entre fornecedor e cliente. Só não pode aparecer duas vezes na lista do mesmo fornecedor.
6. **Documento:** único entre fornecedores não excluídos. O mesmo CPF ou CNPJ pode existir em um cliente e em um fornecedor.
7. **Formato dos nomes:** igual ao de Clientes (`TASK_BACKEND.md` de cidades e nomes): a mesma função para nome e sobrenome da pessoa física e nome do contato; razão social e nome fantasia ficam como digitados. O mínimo de 3 letras vale para o nome completo. Ajuste na função (`common/utils/name.go`), que vale também para Clientes: tratar o ponto como o hífen, para "J.R. SOUZA" virar "J.R. Souza" (hoje vira "J.r. Souza").
8. **Permissões:** as `suppliers.*` existentes. Nenhuma permissão nova.

## O que entra

### Fornecedor
- `person_type` obrigatório, `oneof=F J`, em criar e editar.
- `document_number` normalizado e conferido como no cliente (`utils.NormalizeDocument`, `IsValidCPF`, `IsValidCNPJ`), com as mesmas mensagens. Vários fornecedores sem documento precisam conviver.
- `is_active`: tirar o `binding:"required"`, que recusa `false`, em criar e editar. Todo fornecedor continua nascendo ativo.
- `notes` no detalhe. Documento repetido aponta sempre `document_number` (hoje sai `document`).
- Remover da edição os campos `documents_ids`, `adresses_ids` e `contacts_ids`, que não são usados. Conferir antes que nada os lê.
- Manter a gravação de quem criou e de quem alterou.

### Contatos, endereços e gravação
- Mesmas regras do cliente: listas em `POST` e `PUT` na mesma `s.uow.Execute(...)`; no `PUT`, a lista enviada substitui a atual pelo `id`; sem `addresses` no JSON, os endereços ficam como estão; `id` de outro fornecedor ou de cliente é erro; um principal por lista.
- Excluir o fornecedor exclui (soft delete) os seus contatos e endereços.
- **Reaproveitar, sem copiar:** a normalização e a validação das listas (`customer_lists_validator.go`), a do documento, `syncContacts`, `syncAddresses` e a condição de busca servem aos dois cadastros. Generalizar o que hoje depende do cliente, sem mudar o comportamento de Clientes. A regra do celular único continua só no cliente.

### Busca
- `POST /suppliers/filter` com o campo `search`, igual ao de clientes: nome, razão social, documento ou contato, com ou sem máscara, sem repetir registros. Os filtros atuais continuam.

### Banco
- Índice único de `suppliers.document_number` com a condição `deleted_at IS NULL AND document_number <> ''`, no modelo e numa migração nova `0005_*.sql` (conferir o próximo número livre), no formato da 0003 (idempotente e tolerante a tabela inexistente). **Não** editar as anteriores.
- `contact` e `address` já têm as colunas necessárias.
- **Não** alterar `dbversion.Required` nem `AppVersion`.

## Contrato da API

Todas as rotas já existem, sob `/api/suppliers`. As respostas seguem o envelope padrão.

| Rota | Permissão | Observação |
|---|---|---|
| `POST /filter` | `suppliers.view` | Lista em `data.data`, com `data.pagination` |
| `GET /:id` | `suppliers.view` | Detalhe |
| `POST /` | `suppliers.create` | Devolve o detalhe, 201 |
| `PUT /:id` | `suppliers.edit` | Devolve o detalhe |
| `DELETE /:id` | `suppliers.delete` | |

- **Envio (criar e editar):** `first_name`, `last_name`, `person_type`, `document_number`, `company_name`, `is_active`, `notes`, `contacts` (`ContactRequest`) e `addresses` (`AddressRequest`), com os mesmos tamanhos do cliente.
- **Detalhe:** os mesmos campos de `ApiCustomerDetail`. Lista: os de `ApiCustomer`.
- **Erros de validação:** 400 com `fieldErrors` por caminho (`document_number`, `contacts`, `contacts.0.contact`, `addresses.1.street`). Fornecedor inexistente: 404 na consulta e na exclusão; na edição, igual ao cliente.
- **CEP:** `GET /api/cep/:cep`, já pronto.

## O que fica de fora

- Qualquer arquivo do `Frontend/`.
- Mudança de regra em Clientes, fora o ajuste das iniciais (decisão 7). Se achar defeito lá, avisar no resumo.
- Parte fiscal, tabela `document`, `Document.StateID`, CNPJ com letras em Empresas (CFG-058).
- Condições de pagamento, categorias de fornecedor e vínculo com produtos.

## Arquivos esperados

- `api.core/internal/domain/`: `supplier.go`, `request_size_test.go`
- `api.core/internal/repository/`: `supplier_repository.go`, `customer_repository.go`, `contact_repository.go`, `address_repository.go`
- `api.core/internal/validator/`: `supplier_validator.go`, `customer_validator.go`, `customer_lists_validator.go` (pode ser renomeado)
- `api.core/internal/service/`: `supplier_service.go`, `customer_service.go`, um arquivo comum para contatos e endereços e os testes
- `api.core/internal/handlers/suppliers.go`
- `common/dbversion/migrations/0005_*.sql` e `migrations_test.go`
- Swagger regerado
- `CLAUDE.md` e `GEMINI.md`: em "Campos com máscara", registrar que fornecedores também aceitam o CNPJ com letras

## Critérios de aceite

1. Fornecedor pessoa física só com nome e um contato é criado; sem contato é recusado, com erro em `contacts`.
2. Pessoa jurídica sem CNPJ é recusada; com CNPJ numérico ou `12.ABC.345/01DE-35` é aceita e gravada sem pontuação.
3. Dois fornecedores sem documento convivem; dois com o mesmo documento não; um cliente e um fornecedor podem ter o mesmo.
4. Dois fornecedores podem ter o mesmo celular, e um fornecedor pode ter o de um cliente. Repetido na mesma lista é recusado.
5. `PUT` com `is_active: false` desativa, provado passando pelo bind da requisição.
6. `PUT` cria, altera e remove contatos e endereços; `id` de outro fornecedor ou de cliente é recusado; falha no meio desfaz tudo.
7. Excluir o fornecedor exclui os seus contatos e endereços e não toca nos de clientes.
8. `notes` volta no detalhe; criação e edição gravam o autor.
9. `search` acha por nome, razão social, documento e telefone com máscara.
10. A migração nova roda em banco existente, em banco vazio e duas vezes seguidas.
11. "MARIA" + "DA SILVA" é gravado "Maria" + "da Silva"; "JBS" em pessoa jurídica continua "JBS".
12. Os testes de Clientes passam **sem alteração nas regras que verificam**.

## Verificação

Em `Backend/`:

```powershell
go build work
go test work
```

Os testes de banco são ignorados sem `TEST_DATABASE_URL`: dizer no resumo se **rodaram ou foram ignorados**. Como a tarefa mexe em código comum a Clientes, eles precisam rodar antes da aprovação; sem a variável, pedir ao usuário que a configure.

Em `Backend/microservices/api.gateway/`:

```powershell
swag init -g main.go -d ./,../../common,../api.auth,../api.core --parseDependency
```

Ao terminar: linha do COM-001 (backend) no `PROXIMA_VERSAO.md`, inclusive em "Mudanças que afetam o banco", e a nota `(backend implementado, aguardando teste)` em COM-001 no `BACKLOG.md`, mantendo `[ ]`.

## Andamento
